# IAM MCP — Divine Word Restoration Server

A Go MCP (Model Context Protocol) server that unifies **five ancient manuscript traditions** for biblical text cross-referencing, corruption detection, and restoration.

## Traditions

| # | Tradition | Data |
|---|-----------|------|
| 1 | **Hebrew Tanakh** (Masoretic Text) | 19 books, 11 key passages, 8 word studies |
| 2 | **Septuagint (LXX)** | 9 critical variants, 8 theological terms |
| 3 | **Dead Sea Scrolls** | 14 scrolls, 7 thematic findings |
| 4 | **Aramaic Targums** | 5 documents, 10 passages, 6 Memra studies |
| 5 | **Ethiopian (Ge'ez)** | 13 canon books, 1 Enoch (108ch), Jubilees, 8 Tewahedo positions |

## 13 MCP Tools

- `iam_wisdom_search` — Search across ALL five traditions
- `iam_scripture_lookup` — Hebrew Tanakh passage lookup
- `iam_word_study` — Hebrew word studies (elohim, nephesh, echad, etc.)
- `iam_cross_reference` — Cross-reference a passage across all traditions
- `iam_source_text_search` — Search LXX/DSS/Targum source texts
- `iam_dss_lookup` — Dead Sea Scrolls by ID or keyword
- `iam_targum_search` — Aramaic Targum + Memra studies
- `iam_theme_explore` — Explore themes: watcher, monotheism, sabbath, resurrection
- `ethiopic_canon` — Ethiopian Bible books not in Protestant canon
- `ethiopic_enoch` — 1 Enoch analysis (Watchers, Parables, Luminaries, Dreams, Epistle)
- `ethiopic_jubilees` — Book of Jubilees (calendar, Sabbath, festivals)
- `ethiopic_tewahedo` — Ethiopian Orthodox theology + IAM alignment
- `iam_phase2_status` — System status

## Build & Run

```bash
go build -o iam-mcp .
./iam-mcp
# SSE server on :8760
```

Environment variables:
- `IAM_ADDR` — Listen address (default `:8760`)
- `IAM_BASE_URL` — Base URL for SSE (default `http://localhost:8760`)

## Core Belief Framework

- **ONE God** (strict monotheism — YHWH) — Deuteronomy 6:4
- **Seventh-day Sabbath** (Saturday) — Genesis 2:2-3, Exodus 20:8-11
- **Torah Foundation** — Genesis through Deuteronomy as bedrock
- **Bodily Resurrection** — death = sleep until resurrection (1 Enoch 91:10, Daniel 12:2)
- **Watcher Framework** — Genesis 6:1-4 is supernatural (confirmed by LXX, DSS, Targums, Ethiopian Enoch)
- **God's Appointed Times** — Leviticus 23 festivals on the original 364-day solar calendar
- **Direct Relationship** — no clergy/laity hierarchy

## Why Five Traditions?

Western Christianity reduced the biblical canon and filtered interpretation through Greek philosophical categories (Nicaea 325 CE, Chalcedon 451 CE). By cross-referencing the oldest available manuscript traditions — including texts that predate those councils — IAM identifies where doctrinal corruption entered and what the original text actually said.

The Ethiopian Bible (81 books) preserves texts the Western church excluded. Many of these texts are attested at Qumran and quoted in the New Testament. They were not added by Ethiopia — they were removed by the West.

## License

MIT
