package main

import (
	"embed"
	"encoding/json"
	"log"
	"strings"
)

//go:embed data/*.json
var dataFS embed.FS

// === TANAKH ===

type TanakhBook struct {
	EnglishName    string   `json:"english_name"`
	HebrewName     string   `json:"hebrew_name"`
	Transliteration string  `json:"transliteration"`
	Section        string   `json:"section"`
	ChapterCount   int      `json:"chapter_count"`
	VerseCount     int      `json:"verse_count"`
	KeyThemes      []string `json:"key_themes"`
	ManuscriptNotes string  `json:"manuscript_notes"`
}

type TanakhPassage struct {
	Reference       string `json:"reference"`
	Hebrew          string `json:"hebrew"`
	English         string `json:"english"`
	Tradition       string `json:"tradition"`
	Significance    string `json:"significance"`
	RestorationNotes string `json:"restoration_notes"`
}

type WordStudy struct {
	Hebrew              string `json:"hebrew"`
	Strongs             string `json:"strongs"`
	StandardTranslation string `json:"standard_translation"`
	RestoredMeaning     string `json:"restored_meaning"`
	CorruptionNote      string `json:"corruption_note"`
}

type TanakhDB struct {
	Phase    string                   `json:"phase"`
	Summary  map[string]any           `json:"summary"`
	Books    map[string]TanakhBook    `json:"books"`
	Passages []TanakhPassage          `json:"key_passages"`
	Words    map[string]WordStudy     `json:"word_studies"`
}

// === LXX ===

type LXXVariant struct {
	Reference    string `json:"reference"`
	MTText       string `json:"mt_text"`
	LXXText      string `json:"lxx_text"`
	Impact       string `json:"impact"`
	DoctrinalArea string `json:"doctrinal_area"`
	Restoration  string `json:"restoration"`
	NTUse        string `json:"nt_use"`
}

type LXXTerm struct {
	Greek           string `json:"greek"`
	Transliteration string `json:"transliteration"`
	Hebrew          string `json:"hebrew"`
	RestoredMeaning string `json:"restored_meaning"`
	DoctrinalImpact string `json:"doctrinal_impact"`
}

type LXXDB struct {
	Phase            string               `json:"phase"`
	Summary          map[string]any       `json:"summary"`
	CorruptionReport map[string]any       `json:"corruption_report"`
	Variants         []LXXVariant         `json:"variants"`
	Terms            map[string]LXXTerm   `json:"theological_terms"`
}

// === DSS ===

type DSSScroll struct {
	Name         string `json:"name"`
	Date         string `json:"date"`
	Content      string `json:"content"`
	Significance string `json:"key_significance"`
	Reference    string `json:"reference"`
	LXXAlignment string `json:"lxx_alignment"`
	Impact       string `json:"restoration_impact"`
}

type DSSVariant struct {
	Passage    string `json:"passage"`
	MT         string `json:"mt_reading"`
	DSS        string `json:"dss_reading"`
	LXX        string `json:"lxx_reading"`
	Assessment string `json:"assessment"`
}

type DSSTheme struct {
	Theme       string `json:"theme"`
	Description string `json:"description"`
	Evidence    string `json:"evidence"`
	Impact      string `json:"impact"`
}

type DSSDB struct {
	Scrolls  map[string]DSSScroll `json:"scrolls"`
	Variants []DSSVariant         `json:"textual_variants"`
	Themes   []DSSTheme           `json:"thematic_findings"`
}

// === TARGUM ===

type TargumDoc struct {
	Name            string `json:"name"`
	Covers          string `json:"covers"`
	Date            string `json:"date"`
	Authority       string `json:"authority"`
	Characteristics string `json:"characteristics"`
}

type TargumPassage struct {
	Targum           string `json:"targum"`
	Reference        string `json:"reference"`
	EnglishOfAramaic string `json:"english_of_aramaic"`
	ExpansionType    string `json:"expansion_type"`
	Significance     string `json:"significance"`
	RestorationNotes string `json:"restoration_notes"`
}

type MemraStudy struct {
	Reference              string `json:"reference"`
	MemraFunction          string `json:"memra_function"`
	JohnConnection         string `json:"john_connection"`
	RestorationSignificance string `json:"restoration_significance"`
}

type TargumDB struct {
	Phase     string                  `json:"phase"`
	Summary   map[string]any          `json:"summary"`
	JohnLogos map[string]any          `json:"john_logos_analysis"`
	Messianic map[string]any          `json:"messianic_summary"`
	Documents map[string]TargumDoc    `json:"documents"`
	Passages  []TargumPassage         `json:"passages"`
	Memra     []MemraStudy            `json:"memra_studies"`
}

// === GLOBALS ===

var (
	tanakhData TanakhDB
	lxxData    LXXDB
	dssData    DSSDB
	targumData TargumDB
)

func loadTraditions() {
	loadJSON("data/tanakh_db_export.json", &tanakhData)
	loadJSON("data/lxx_xref_export.json", &lxxData)
	loadJSON("data/dss_analysis_export.json", &dssData)
	loadJSON("data/targum_analysis_export.json", &targumData)

	log.Printf("Loaded: Tanakh(%d books, %d passages, %d words) LXX(%d variants, %d terms) DSS(%d scrolls, %d variants, %d themes) Targum(%d docs, %d passages, %d memra)",
		len(tanakhData.Books), len(tanakhData.Passages), len(tanakhData.Words),
		len(lxxData.Variants), len(lxxData.Terms),
		len(dssData.Scrolls), len(dssData.Variants), len(dssData.Themes),
		len(targumData.Documents), len(targumData.Passages), len(targumData.Memra))
}

func loadJSON(path string, v any) {
	data, err := dataFS.ReadFile(path)
	if err != nil {
		log.Fatalf("FATAL: could not load %s: %v", path, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		log.Fatalf("FATAL: could not parse %s: %v", path, err)
	}
}

func searchAll(query string) map[string]any {
	q := strings.ToLower(query)
	results := map[string]any{}

	// Tanakh passages
	var tanakhHits []TanakhPassage
	for _, p := range tanakhData.Passages {
		if strings.Contains(strings.ToLower(p.Reference+p.English+p.Significance+p.RestorationNotes), q) {
			tanakhHits = append(tanakhHits, p)
		}
	}
	if len(tanakhHits) > 0 {
		results["tanakh"] = tanakhHits
	}

	// Tanakh word studies
	var wordHits []map[string]any
	for name, w := range tanakhData.Words {
		if strings.Contains(strings.ToLower(name+w.Hebrew+w.StandardTranslation+w.RestoredMeaning+w.CorruptionNote), q) {
			wordHits = append(wordHits, map[string]any{"word": name, "study": w})
		}
	}
	if len(wordHits) > 0 {
		results["word_studies"] = wordHits
	}

	// LXX variants
	var lxxHits []LXXVariant
	for _, v := range lxxData.Variants {
		if strings.Contains(strings.ToLower(v.Reference+v.Impact+v.Restoration+v.MTText+v.LXXText+v.DoctrinalArea), q) {
			lxxHits = append(lxxHits, v)
		}
	}
	if len(lxxHits) > 0 {
		results["lxx"] = lxxHits
	}

	// LXX terms
	var termHits []map[string]any
	for name, t := range lxxData.Terms {
		if strings.Contains(strings.ToLower(name+t.Greek+t.Hebrew+t.RestoredMeaning+t.DoctrinalImpact), q) {
			termHits = append(termHits, map[string]any{"term": name, "data": t})
		}
	}
	if len(termHits) > 0 {
		results["lxx_terms"] = termHits
	}

	// DSS scrolls
	var dssHits []map[string]any
	for id, s := range dssData.Scrolls {
		if strings.Contains(strings.ToLower(id+s.Name+s.Content+s.Significance+s.Reference), q) {
			dssHits = append(dssHits, map[string]any{"id": id, "scroll": s})
		}
	}
	if len(dssHits) > 0 {
		results["dss"] = dssHits
	}

	// Targum passages
	var targumHits []TargumPassage
	for _, p := range targumData.Passages {
		if strings.Contains(strings.ToLower(p.Reference+p.Significance+p.EnglishOfAramaic+p.Targum), q) {
			targumHits = append(targumHits, p)
		}
	}
	if len(targumHits) > 0 {
		results["targum"] = targumHits
	}

	// Targum Memra
	var memraHits []MemraStudy
	for _, m := range targumData.Memra {
		if strings.Contains(strings.ToLower(m.Reference+m.MemraFunction+m.JohnConnection+m.RestorationSignificance), q) {
			memraHits = append(memraHits, m)
		}
	}
	if len(memraHits) > 0 {
		results["memra"] = memraHits
	}

	// Ethiopian Enoch
	var enochHits []EnochPassage
	for _, s := range EnochSections {
		for _, p := range s.KeyPassages {
			if strings.Contains(strings.ToLower(p.Reference+p.Content+p.NTParallel+p.Framework), q) {
				enochHits = append(enochHits, p)
			}
		}
	}
	if len(enochHits) > 0 {
		results["ethiopic_enoch"] = enochHits
	}

	return results
}
