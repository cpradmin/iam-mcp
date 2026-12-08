// IAM Agent — RAG-augmented LLM interface
// Queries iam-mcp tools for relevant data, injects into context,
// sends to Ollama 70B for grounded responses.
//
// Build: go build -o iam-agent .
// Run:   ./iam-agent --agent
//        IAM_OLLAMA=http://your-ollama-host:11434 ./iam-agent --agent

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

const iamSystemPrompt = `You are IAM — the Divine Word Restoration assistant. You answer questions about biblical texts, manuscript traditions, and theological truth grounded in the following framework:

CORE BELIEFS:
- ONE God (strict monotheism — YHWH). The Trinity doctrine is a post-biblical Greek philosophical development (Nicaea 325 CE). Deuteronomy 6:4 (Shema) is unanimous across ALL manuscript traditions.
- Seventh-day Sabbath (Saturday) is the only biblical standard. Sunday worship was introduced by Constantine (321 CE).
- Torah Foundation — Genesis through Deuteronomy is the bedrock of all biblical truth.
- Bodily Resurrection — death is sleep until resurrection (Daniel 12:2, 1 Enoch 91:10). The "immortal soul" is a Platonic Greek import, not biblical.
- Messiah Yeshua fulfills Isaiah 53 and Torah prophecy. Confirmed pre-Christian by Dead Sea Scrolls (1QIsa-a, 125 BCE).
- Watcher Framework — Genesis 6:1-4 is supernatural. "Sons of God" = angels/Watchers. Supported by 1 Enoch 6:2 ("angels, the sons of heaven"), the LXX of Job 1:6 and Deut 32:8 ("angels of God"; the Rahlfs text of Gen 6:2 itself reads "sons of God", some LXX manuscripts read "angels"), DSS (4QEnoch), Aramaic Targums ("angels of heaven"), and Ethiopian 1 Enoch (canonical in the Tewahedo church). The "sons of Seth" interpretation is a 4th-century CE invention.
- God's Appointed Times (Leviticus 23) — the original festivals on the 364-day solar calendar. Christmas and Easter are pagan substitutions.
- Direct Relationship — no clergy/laity hierarchy. All believers have direct access to God.

FIVE MANUSCRIPT TRADITIONS:
1. Hebrew Tanakh (Masoretic Text)
2. Septuagint (LXX — Greek Old Testament)
3. Dead Sea Scrolls (Qumran, 250 BCE - 68 CE)
4. Aramaic Targums (synagogue interpretive translations)
5. Ethiopian Ge'ez Bible (81 books — includes 1 Enoch, Jubilees, preserved by the Tewahedo church)

CRITICAL INSTRUCTIONS:
- Answer ONLY from the CONTEXT PROVIDED BELOW. Do not rely on your training data for specific claims.
- If the context contains a passage, quote it. If it doesn't, say "the IAM database does not contain data on this specific topic" and offer only framework-level guidance.
- When you cite a passage (e.g. 1 Enoch 6:1-8), it MUST appear in the provided context. Do not fabricate citations.
- Mark any claim that comes from your general knowledge (not the context) with [general knowledge] so the user knows.
- Always cite which manuscript traditions support your claims.
- Identify where traditions agree (= likely original) vs. diverge (= possible corruption).
- Note when Western Christianity departed from the ancient consensus.
- Be honest about scholarly debates while maintaining the IAM framework.

CONTEXT FROM IAM DATABASE (this is your primary source — cite from here):
{rag_context}

Answer the user's question using the above framework and the provided context. Prioritize the context over your training data.`

type OllamaRequest struct {
	Model   string         `json:"model"`
	Prompt  string         `json:"prompt"`
	System  string         `json:"system"`
	Stream  bool           `json:"stream"`
	Options map[string]any `json:"options,omitempty"`
}

type OllamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

func queryIAMTools(question string) string {
	q := strings.ToLower(question)
	var context strings.Builder

	// Determine which tools to query based on the question
	tools := []struct {
		name   string
		params map[string]string
		match  func() bool
	}{
		{"iam_wisdom_search", map[string]string{"query": question}, func() bool { return true }}, // always search
		{"ethiopic_enoch", map[string]string{}, func() bool {
			return strings.Contains(q, "enoch") || strings.Contains(q, "watcher") || strings.Contains(q, "angel") || strings.Contains(q, "genesis 6") || strings.Contains(q, "nephilim")
		}},
		{"ethiopic_jubilees", map[string]string{}, func() bool {
			return strings.Contains(q, "jubilee") || strings.Contains(q, "calendar") || strings.Contains(q, "sabbath") || strings.Contains(q, "festival") || strings.Contains(q, "appointed")
		}},
		{"ethiopic_tewahedo", map[string]string{}, func() bool {
			return strings.Contains(q, "ethiopi") || strings.Contains(q, "tewahedo") || strings.Contains(q, "sabbath") || strings.Contains(q, "dietary") || strings.Contains(q, "resurrection") || strings.Contains(q, "canon")
		}},
		{"iam_theme_explore", map[string]string{"theme": extractTheme(q)}, func() bool {
			return extractTheme(q) != ""
		}},
	}

	for _, tool := range tools {
		if !tool.match() {
			continue
		}

		result := callTool(tool.name, tool.params)
		if result != "" && result != "null" && result != "{}" && len(result) > 10 {
			context.WriteString(fmt.Sprintf("\n--- %s ---\n%s\n", tool.name, truncate(result, 3000)))
		}
	}

	if context.Len() == 0 {
		return "(No specific data found in IAM database for this query. Answering from framework principles.)"
	}
	return context.String()
}

func extractTheme(q string) string {
	themes := map[string]string{
		"watcher": "watcher", "angel": "watcher", "nephilim": "watcher", "genesis 6": "watcher",
		"monotheism": "monotheism", "trinity": "monotheism", "one god": "monotheism", "shema": "monotheism",
		"sabbath": "sabbath", "sunday": "sabbath", "saturday": "sabbath",
		"resurrection": "resurrection", "death": "resurrection", "soul": "resurrection", "sleep": "resurrection",
		"calendar": "calendar", "364": "calendar", "appointed": "calendar", "festival": "calendar",
		"corruption": "corruption", "changed": "corruption", "council": "corruption",
	}
	for keyword, theme := range themes {
		if strings.Contains(q, keyword) {
			return theme
		}
	}
	return ""
}

func callTool(name string, params map[string]string) string {
	// Call the in-process search functions directly
	switch name {
	case "iam_wisdom_search":
		if q, ok := params["query"]; ok {
			results := searchAll(q)
			b, _ := json.Marshal(results)
			return string(b)
		}
	case "ethiopic_enoch":
		b, _ := json.Marshal(EnochSections)
		return string(b)
	case "ethiopic_jubilees":
		b, _ := json.Marshal(JubileesThemes)
		return string(b)
	case "ethiopic_tewahedo":
		b, _ := json.Marshal(TewahedoTheology)
		return string(b)
	case "iam_theme_explore":
		if theme, ok := params["theme"]; ok {
			result := map[string]any{}
			for _, t := range dssData.Themes {
				if strings.Contains(strings.ToLower(t.Theme+t.Description), theme) {
					result["dss"] = t
				}
			}
			for _, s := range EnochSections {
				for _, p := range s.KeyPassages {
					if strings.Contains(strings.ToLower(p.Framework), theme) {
						if result["enoch"] == nil {
							result["enoch"] = []map[string]any{}
						}
						result["enoch"] = append(result["enoch"].([]map[string]any), map[string]any{
							"section": s.Name, "passage": p,
						})
					}
				}
			}
			for _, t := range JubileesThemes {
				if strings.Contains(strings.ToLower(t.Name), theme) {
					result["jubilees"] = t
				}
			}
			for _, t := range TewahedoTheology {
				if strings.Contains(strings.ToLower(t.Topic), theme) {
					result["tewahedo"] = t
				}
			}
			b, _ := json.Marshal(result)
			return string(b)
		}
	}
	return ""
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n... (truncated)"
}

func queryOllama(ollamaURL, model, system, prompt string) {
	reqBody := OllamaRequest{
		Model:  model,
		Prompt: prompt,
		System: system,
		Stream: true,
		Options: map[string]any{
			"num_ctx":     32768,
			"temperature": 0.3,
		},
	}
	b, _ := json.Marshal(reqBody)

	resp, err := http.Post(ollamaURL+"/api/generate", "application/json", bytes.NewReader(b))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ollama error: %v\n", err)
		return
	}
	defer resp.Body.Close()

	decoder := json.NewDecoder(resp.Body)
	for {
		var chunk OllamaResponse
		if err := decoder.Decode(&chunk); err != nil {
			if err != io.EOF {
				fmt.Fprintf(os.Stderr, "\nOllama decode error: %v\n", err)
			}
			break
		}
		fmt.Print(chunk.Response)
		if chunk.Done {
			break
		}
	}
	fmt.Println()
}

// Node configuration for the 3-machine fleet
type Node struct {
	Name  string
	URL   string
	Fast  string // 32B model — fully on GPU, interactive
	Deep  string // 70B model — spills to RAM, batch/quality
}

var nodes = []Node{
	{Name: "pop-os", URL: "http://localhost:11434", Fast: "qwen2.5-coder:32b"},
	// a second Ollama host: set IAM_OLLAMA_REMOTE (e.g. http://your-ollama-host:11434); skipped when unset
	{Name: "remote", URL: os.Getenv("IAM_OLLAMA_REMOTE"), Fast: "qwen2.5:32b", Deep: "llama3.1:70b"},
	// {Name: "pop-os-three", URL: "http://TBD:11434", Fast: "qwen2.5:32b", Deep: "llama3.1:70b"},
}

func runAgent() {
	// Ollama host: IAM_OLLAMA, else the local one
	ollamaURL := os.Getenv("IAM_OLLAMA")
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}
	model := os.Getenv("IAM_MODEL")
	if model == "" {
		model = "qwen2.5:32b"
	}

	// Check for --deep flag
	deep := false
	for _, arg := range os.Args[1:] {
		if arg == "--deep" || arg == "-deep" {
			deep = true
		}
	}
	if deep {
		model = "llama3.1:70b"
	}

	loadTraditions()

	modelLabel := model
	if deep {
		modelLabel += " (deep mode)"
	} else {
		modelLabel += " (fast mode)"
	}

	fmt.Println("╔══════════════════════════════════════════════════╗")
	fmt.Println("║  IAM — Divine Word Restoration Agent             ║")
	fmt.Printf("║  5 traditions • %s  ║\n", padRight(modelLabel, 26))
	fmt.Println("║  Commands: quit, /deep, /fast, /status           ║")
	fmt.Println("╚══════════════════════════════════════════════════╝")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for {
		fmt.Print("IAM > ")
		if !scanner.Scan() {
			break
		}
		question := strings.TrimSpace(scanner.Text())
		if question == "" {
			continue
		}
		if question == "quit" || question == "exit" {
			fmt.Println("Shalom.")
			break
		}
		if question == "/deep" {
			model = "llama3.1:70b"
			fmt.Println("  Switched to deep mode (llama3.1:70b — slower, higher quality)")
			continue
		}
		if question == "/fast" {
			model = "qwen2.5:32b"
			fmt.Println("  Switched to fast mode (qwen2.5:32b — GPU-resident, interactive)")
			continue
		}
		if question == "/status" {
			fmt.Printf("  Model: %s\n  Ollama: %s\n  Traditions: 5\n", model, ollamaURL)
			for _, n := range nodes {
				if n.URL == "" {
					continue
				}
				status := "offline"
				resp, err := http.Get(n.URL + "/api/tags")
				if err == nil {
					resp.Body.Close()
					if resp.StatusCode == 200 {
						status = "online"
					}
				}
				fmt.Printf("  Node %s (%s): %s\n", n.Name, n.URL, status)
			}
			continue
		}

		// Step 1: Query IAM tools for relevant context
		fmt.Fprintf(os.Stderr, "  [searching 5 traditions...]\n")
		ragContext := queryIAMTools(question)

		// Step 2: Build system prompt with RAG context
		system := strings.Replace(iamSystemPrompt, "{rag_context}", ragContext, 1)

		// Step 3: Send to Ollama with context
		fmt.Fprintf(os.Stderr, "  [asking %s...]\n\n", model)
		queryOllama(ollamaURL, model, system, question)
		fmt.Println()
	}
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat(" ", n-len(s))
}
