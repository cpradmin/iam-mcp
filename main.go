// IAM — Divine Word Restoration MCP Server (Go)
// Unified server for ALL manuscript traditions:
//   1. Hebrew Tanakh (Masoretic Text)
//   2. Septuagint (LXX — Greek Old Testament)
//   3. Dead Sea Scrolls (Qumran)
//   4. Aramaic Targums
//   5. Ethiopian (Ge'ez) — Tewahedo Canon
// Plus corruption detection and cross-referencing.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const version = "1.0.0"

func toJSON(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

func fold(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func argString(req mcp.CallToolRequest, key string) string {
	if m, ok := req.Params.Arguments.(map[string]any); ok {
		if v, ok := m[key]; ok {
			if s, ok := v.(string); ok {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var isAgent bool

func main() {
	for _, arg := range os.Args[1:] {
		if arg == "--agent" || arg == "-agent" {
			isAgent = true
		}
	}
	if isAgent {
		runAgent()
		return
	}

	addr := os.Getenv("IAM_ADDR")
	if addr == "" {
		addr = ":8760"
	}
	baseURL := os.Getenv("IAM_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost" + addr
	}

	loadTraditions()

	s := server.NewMCPServer("iam-mcp", version,
		server.WithToolCapabilities(true),
		server.WithRecovery(),
	)

	// === PHASE 1: Core Restoration Tools ===

	// iam_wisdom_search — search across ALL traditions
	s.AddTool(mcp.NewTool("iam_wisdom_search",
		mcp.WithDescription("Search across ALL five manuscript traditions (Hebrew, LXX, DSS, Targum, Ethiopian) for a topic, passage, or keyword. Returns matches from every tradition that has relevant content."),
		mcp.WithString("query", mcp.Required(), mcp.Description("Search term: passage reference, topic, Hebrew word, theme")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query := argString(req, "query")
		if query == "" {
			return mcp.NewToolResultError("query required"), nil
		}
		results := searchAll(query)
		results["query"] = query
		results["traditions_searched"] = 5
		return mcp.NewToolResultText(toJSON(results)), nil
	})

	// iam_scripture_lookup — Hebrew source text
	s.AddTool(mcp.NewTool("iam_scripture_lookup",
		mcp.WithDescription("Look up a scripture passage in the Hebrew Tanakh source text database. Returns Hebrew text, transliteration, translation, and theological significance."),
		mcp.WithString("reference", mcp.Required(), mcp.Description("Scripture reference (e.g. 'Deuteronomy 6:4', 'Isaiah 53', 'Genesis 6')")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ref := fold(argString(req, "reference"))
		var hits []TanakhPassage
		for _, p := range tanakhData.Passages {
			if strings.Contains(fold(p.Reference), ref) {
				hits = append(hits, p)
			}
		}
		if len(hits) == 0 {
			return mcp.NewToolResultText(toJSON(map[string]any{
				"reference": ref,
				"found": false,
				"available": func() []string {
					var refs []string
					for _, p := range tanakhData.Passages {
						refs = append(refs, p.Reference)
					}
					return refs
				}(),
			})), nil
		}
		return mcp.NewToolResultText(toJSON(hits)), nil
	})

	// iam_word_study — Hebrew word studies
	s.AddTool(mcp.NewTool("iam_word_study",
		mcp.WithDescription("Deep study of a Hebrew word — original meaning, occurrences, key usages across the Tanakh."),
		mcp.WithString("word", mcp.Required(), mcp.Description("Word to study (English or Hebrew, e.g. 'nephesh', 'echad', 'shema', 'elohim')")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		word := fold(argString(req, "word"))
		var hits []map[string]any
		for name, w := range tanakhData.Words {
			if strings.Contains(fold(name+w.Hebrew+w.StandardTranslation+w.RestoredMeaning+w.CorruptionNote), word) {
				hits = append(hits, map[string]any{"word": name, "study": w})
			}
		}
		if len(hits) == 0 {
			return mcp.NewToolResultText(toJSON(map[string]any{
				"word": word, "found": false,
				"available": func() []string {
					var ws []string
					for name, w := range tanakhData.Words {
						ws = append(ws, fmt.Sprintf("%s (%s) — %s", name, w.Hebrew, w.StandardTranslation))
					}
					return ws
				}(),
			})), nil
		}
		return mcp.NewToolResultText(toJSON(hits)), nil
	})

	// iam_cross_reference — cross-reference a passage across ALL traditions
	s.AddTool(mcp.NewTool("iam_cross_reference",
		mcp.WithDescription("Cross-reference a passage across Hebrew MT, LXX, Dead Sea Scrolls, Targum, and Ethiopian texts. Shows where traditions agree and diverge — the core of corruption detection."),
		mcp.WithString("passage", mcp.Required(), mcp.Description("Passage to cross-reference (e.g. 'Genesis 6', 'Deuteronomy 32:8', 'Isaiah 53')")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		passage := fold(argString(req, "passage"))
		result := map[string]any{"passage": passage}

		// Hebrew
		for _, p := range tanakhData.Passages {
			if strings.Contains(fold(p.Reference), passage) {
				result["hebrew_mt"] = p
				break
			}
		}
		// LXX
		for _, v := range lxxData.Variants {
			if strings.Contains(fold(v.Reference), passage) {
				result["lxx"] = v
				break
			}
		}
		// DSS
		for _, s := range dssData.Scrolls {
			if strings.Contains(fold(s.Reference+s.Content), passage) {
				result["dss"] = s
				break
			}
		}
		// Targum
		for _, p := range targumData.Passages {
			if strings.Contains(fold(p.Reference), passage) {
				result["targum"] = p
				break
			}
		}
		// Ethiopian/Enoch
		for _, s := range EnochSections {
			for _, p := range s.KeyPassages {
				if strings.Contains(fold(p.Reference+p.NTParallel+p.Content), passage) {
					result["ethiopic"] = map[string]any{
						"section": s.Name,
						"passage": p,
					}
					break
				}
			}
		}

		return mcp.NewToolResultText(toJSON(result)), nil
	})

	// iam_source_text_search — search Phase 2 source texts
	s.AddTool(mcp.NewTool("iam_source_text_search",
		mcp.WithDescription("Search across all Phase 2 source text databases: LXX variants, DSS scrolls, Targum passages."),
		mcp.WithString("query", mcp.Required(), mcp.Description("Search term")),
		mcp.WithString("tradition", mcp.Description("Filter by tradition: 'lxx', 'dss', 'targum', or omit for all")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query := fold(argString(req, "query"))
		tradition := fold(argString(req, "tradition"))
		result := map[string]any{"query": query}

		if tradition == "" || tradition == "lxx" {
			var hits []LXXVariant
			for _, v := range lxxData.Variants {
				if strings.Contains(fold(v.Reference+v.Impact+v.MTText+v.LXXText+v.DoctrinalArea), query) {
					hits = append(hits, v)
				}
			}
			if len(hits) > 0 {
				result["lxx_variants"] = hits
			}
		}
		if tradition == "" || tradition == "dss" {
			var hits []DSSScroll
			for _, s := range dssData.Scrolls {
				if strings.Contains(fold(s.Name+s.Content+s.Significance+s.Reference), query) {
					hits = append(hits, s)
				}
			}
			if len(hits) > 0 {
				result["dss_scrolls"] = hits
			}
		}
		if tradition == "" || tradition == "targum" {
			var hits []TargumPassage
			for _, p := range targumData.Passages {
				if strings.Contains(fold(p.Reference+p.EnglishOfAramaic+p.Significance+p.Targum), query) {
					hits = append(hits, p)
				}
			}
			if len(hits) > 0 {
				result["targum_passages"] = hits
			}
		}

		return mcp.NewToolResultText(toJSON(result)), nil
	})

	// iam_dss_lookup — Dead Sea Scrolls specific
	s.AddTool(mcp.NewTool("iam_dss_lookup",
		mcp.WithDescription("Look up a specific Dead Sea Scroll by ID (e.g. '4QDeut', '1QIsa', '4QEnoch', '4QPsa') or search DSS thematic findings."),
		mcp.WithString("scroll", mcp.Required(), mcp.Description("Scroll ID or search term")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		scroll := fold(argString(req, "scroll"))
		// Direct lookup
		if s, ok := dssData.Scrolls[scroll]; ok {
			return mcp.NewToolResultText(toJSON(s)), nil
		}
		// Search
		var hits []DSSScroll
		for id, s := range dssData.Scrolls {
			if strings.Contains(fold(id+s.Name+s.Content), scroll) {
				hits = append(hits, s)
			}
		}
		// Also search themes
		var themes []DSSTheme
		for _, t := range dssData.Themes {
			if strings.Contains(fold(t.Theme+t.Description), scroll) {
				themes = append(themes, t)
			}
		}
		return mcp.NewToolResultText(toJSON(map[string]any{
			"query": scroll, "scrolls": hits, "themes": themes,
		})), nil
	})

	// iam_targum_search — Aramaic Targum
	s.AddTool(mcp.NewTool("iam_targum_search",
		mcp.WithDescription("Search Aramaic Targum passages and Memra (Word) studies. The Targums reveal how ancient synagogues interpreted Hebrew scripture."),
		mcp.WithString("query", mcp.Required(), mcp.Description("Search term or passage reference")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query := fold(argString(req, "query"))
		var passages []TargumPassage
		for _, p := range targumData.Passages {
			if strings.Contains(fold(p.Reference+p.EnglishOfAramaic+p.Significance+p.Targum), query) {
				passages = append(passages, p)
			}
		}
		var memra []MemraStudy
		for _, m := range targumData.Memra {
			if strings.Contains(fold(m.Reference+m.MemraFunction+m.JohnConnection+m.RestorationSignificance), query) {
				memra = append(memra, m)
			}
		}
		return mcp.NewToolResultText(toJSON(map[string]any{
			"query": query, "passages": passages, "memra_studies": memra,
		})), nil
	})

	// iam_theme_explore — explore restoration themes
	s.AddTool(mcp.NewTool("iam_theme_explore",
		mcp.WithDescription("Explore IAM restoration themes: watcher, monotheism, sabbath, resurrection, appointed_times, calendar, corruption, eschatology, day_of_the_lord, judgment. Returns evidence from all traditions."),
		mcp.WithString("theme", mcp.Required(), mcp.Description("Theme: watcher, monotheism, sabbath, resurrection, appointed_times, calendar, corruption, eschatology, day_of_the_lord, judgment")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		theme := fold(argString(req, "theme"))
		result := map[string]any{"theme": theme}

		// Expand eschatology aliases so they also match "judgment", "day" content
		searchTerms := []string{theme}
		if strings.Contains(theme, "eschatol") || strings.Contains(theme, "day_of") || strings.Contains(theme, "end_time") {
			searchTerms = append(searchTerms, "judgment", "day of yhwh", "eschatol", "resurrection", "day of the lord")
		}

		matchesAny := func(text string) bool {
			lower := fold(text)
			for _, t := range searchTerms {
				if strings.Contains(lower, t) {
					return true
				}
			}
			return false
		}

		// Tanakh passages
		var tanakhHits []TanakhPassage
		for _, p := range tanakhData.Passages {
			if matchesAny(p.Reference + p.English + p.Significance + p.RestorationNotes) {
				tanakhHits = append(tanakhHits, p)
			}
		}
		if len(tanakhHits) > 0 {
			result["tanakh"] = tanakhHits
		}

		// Tanakh word studies
		var wordHits []map[string]any
		for name, w := range tanakhData.Words {
			if matchesAny(name + w.Hebrew + w.StandardTranslation + w.RestoredMeaning + w.CorruptionNote) {
				wordHits = append(wordHits, map[string]any{"word": name, "study": w})
			}
		}
		if len(wordHits) > 0 {
			result["word_studies"] = wordHits
		}

		// DSS themes
		var dssThemes []DSSTheme
		for _, t := range dssData.Themes {
			if matchesAny(t.Theme + t.Description) {
				dssThemes = append(dssThemes, t)
			}
		}
		if len(dssThemes) > 0 {
			result["dss"] = dssThemes
		}

		// Enoch passages by framework
		var enochHits []map[string]any
		for _, s := range EnochSections {
			for _, p := range s.KeyPassages {
				if matchesAny(p.Framework + p.Content) {
					enochHits = append(enochHits, map[string]any{
						"section": s.Name, "passage": p,
					})
				}
			}
		}
		if len(enochHits) > 0 {
			result["ethiopic_enoch"] = enochHits
		}

		// Jubilees themes
		for _, t := range JubileesThemes {
			if matchesAny(t.Name) {
				result["jubilees"] = t
			}
		}

		// Tewahedo positions
		for _, t := range TewahedoTheology {
			if matchesAny(t.Topic + t.IAMAlignment) {
				result["tewahedo"] = t
			}
		}

		return mcp.NewToolResultText(toJSON(result)), nil
	})

	// === PHASE 5: Ethiopian Canon Tools ===

	s.AddTool(mcp.NewTool("ethiopic_canon",
		mcp.WithDescription("List books in the Ethiopian Bible not in the Protestant canon. Filter by 'qumran', 'nt', 'apocalyptic', 'wisdom', 'historical'."),
		mcp.WithString("filter", mcp.Description("Optional filter")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		filter := fold(argString(req, "filter"))
		var results []Book
		for _, b := range EthiopicCanon {
			if filter == "" ||
				(filter == "qumran" && b.QumranFound) ||
				(filter == "nt" && b.QuotedInNT) ||
				filter == fold(b.Category) {
				results = append(results, b)
			}
		}
		return mcp.NewToolResultText(toJSON(map[string]any{"total": len(results), "books": results})), nil
	})

	s.AddTool(mcp.NewTool("ethiopic_enoch",
		mcp.WithDescription("1 Enoch deep analysis — 108 chapters, 5 sections, key passages with NT parallels."),
		mcp.WithString("section", mcp.Description("Optional: 'watchers', 'parables', 'luminaries', 'dreams', 'epistle'")),
		mcp.WithString("framework", mcp.Description("Optional: 'watcher', 'monotheism', 'resurrection', 'calendar', 'judgment'")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		section := fold(argString(req, "section"))
		framework := fold(argString(req, "framework"))
		var results []EnochSection
		for _, s := range EnochSections {
			if section != "" && !strings.Contains(fold(s.Name), section) {
				continue
			}
			if framework != "" {
				filtered := s
				filtered.KeyPassages = nil
				for _, p := range s.KeyPassages {
					if fold(p.Framework) == framework {
						filtered.KeyPassages = append(filtered.KeyPassages, p)
					}
				}
				if len(filtered.KeyPassages) > 0 {
					results = append(results, filtered)
				}
			} else {
				results = append(results, s)
			}
		}
		return mcp.NewToolResultText(toJSON(results)), nil
	})

	s.AddTool(mcp.NewTool("ethiopic_jubilees",
		mcp.WithDescription("Book of Jubilees — calendar, Sabbath, festivals, Watcher narrative, monotheism."),
		mcp.WithString("theme", mcp.Description("Optional: 'calendar', 'sabbath', 'watcher', 'festival', 'monotheism'")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		theme := fold(argString(req, "theme"))
		var results []JubileesTheme
		for _, t := range JubileesThemes {
			if theme == "" || strings.Contains(fold(t.Name), theme) {
				results = append(results, t)
			}
		}
		return mcp.NewToolResultText(toJSON(results)), nil
	})

	s.AddTool(mcp.NewTool("ethiopic_tewahedo",
		mcp.WithDescription("Ethiopian Orthodox Tewahedo Church theology — Sabbath, dietary laws, resurrection, canon scope, monotheism."),
		mcp.WithString("topic", mcp.Description("Optional: 'sabbath', 'dietary', 'circumcision', 'christology', 'ark', 'canon', 'monotheism', 'resurrection'")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		topic := fold(argString(req, "topic"))
		var results []TewahedoPosition
		for _, t := range TewahedoTheology {
			if topic == "" || strings.Contains(fold(t.Topic), topic) {
				results = append(results, t)
			}
		}
		return mcp.NewToolResultText(toJSON(map[string]any{"total": len(results), "positions": results})), nil
	})

	// iam_phase2_status — system status
	s.AddTool(mcp.NewTool("iam_phase2_status",
		mcp.WithDescription("Show the current status of all IAM manuscript tradition integrations and tool availability."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return mcp.NewToolResultText(toJSON(map[string]any{
			"version": version,
			"language": "Go",
			"traditions": map[string]any{
				"1_hebrew_tanakh": map[string]any{"books": len(tanakhData.Books), "passages": len(tanakhData.Passages), "word_studies": len(tanakhData.Words), "status": "active"},
				"2_septuagint_lxx": map[string]any{"variants": len(lxxData.Variants), "terms": len(lxxData.Terms), "status": "active"},
				"3_dead_sea_scrolls": map[string]any{"scrolls": len(dssData.Scrolls), "variants": len(dssData.Variants), "themes": len(dssData.Themes), "status": "active"},
				"4_aramaic_targum": map[string]any{"documents": len(targumData.Documents), "passages": len(targumData.Passages), "memra_studies": len(targumData.Memra), "status": "active"},
				"5_ethiopic_geez": map[string]any{"canon_books": len(EthiopicCanon), "enoch_sections": len(EnochSections), "jubilees_themes": len(JubileesThemes), "tewahedo_positions": len(TewahedoTheology), "status": "active"},
			},
			"tools": 13,
			"note": "Ported from Python to Go. Single sovereign binary. All five manuscript traditions unified.",
		})), nil
	})

	transport := os.Getenv("IAM_TRANSPORT")
	if transport == "" {
		transport = "stdio"
	}

	log.SetOutput(os.Stderr)
	log.Printf("IAM MCP %s | Go | 13 tools | 5 traditions | %s", version, transport)
	log.Printf("  Hebrew Tanakh: %d books, %d passages, %d word studies", len(tanakhData.Books), len(tanakhData.Passages), len(tanakhData.Words))
	log.Printf("  Septuagint LXX: %d variants, %d terms", len(lxxData.Variants), len(lxxData.Terms))
	log.Printf("  Dead Sea Scrolls: %d scrolls, %d variants, %d themes", len(dssData.Scrolls), len(dssData.Variants), len(dssData.Themes))
	log.Printf("  Aramaic Targum: %d documents, %d passages, %d Memra studies", len(targumData.Documents), len(targumData.Passages), len(targumData.Memra))
	log.Printf("  Ethiopian Ge'ez: %d canon books, %d Enoch sections, %d Jubilees themes, %d Tewahedo positions", len(EthiopicCanon), len(EnochSections), len(JubileesThemes), len(TewahedoTheology))

	if transport == "sse" {
		sse := server.NewSSEServer(s, server.WithBaseURL(baseURL))
		if err := sse.Start(addr); err != nil {
			log.Fatal(err)
		}
	} else {
		stdio := server.NewStdioServer(s)
		if err := stdio.Listen(context.Background(), os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
	}
}
