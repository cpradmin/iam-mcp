package main

// Ethiopian Orthodox Tewahedo Canon — books NOT in Protestant 66-book canon
// The Ge'ez Bible preserves texts excluded by Western councils, many of which
// predate those councils and are attested at Qumran (Dead Sea Scrolls).

type Book struct {
	Name        string   `json:"name"`
	GeezName    string   `json:"geez_name"`
	Chapters    int      `json:"chapters"`
	DateBCE     string   `json:"date_composed"`
	Category    string   `json:"category"`
	QumranFound bool     `json:"qumran_found"`
	QuotedInNT  bool     `json:"quoted_in_nt"`
	NTRefs      []string `json:"nt_references,omitempty"`
	WhyExcluded string   `json:"why_excluded"`
	KeyThemes   []string `json:"key_themes"`
	Summary     string   `json:"summary"`
}

var EthiopicCanon = []Book{
	{
		Name: "1 Enoch (Ethiopic Enoch)", GeezName: "መጽሐፈ ሄኖክ", Chapters: 108,
		DateBCE: "300-100 BCE", Category: "apocalyptic",
		QumranFound: true, QuotedInNT: true,
		NTRefs: []string{"Jude 1:14-15 quotes 1 Enoch 1:9", "Jude 1:6 references Watchers", "2 Peter 2:4 references imprisoned angels", "Rev 20:1-3 parallels Enoch binding of Azazel"},
		WhyExcluded: "Excluded at Council of Laodicea (363 CE) and by Augustine/Jerome. Deemed too apocalyptic and its angel theology conflicted with emerging church hierarchy. Ethiopian church never received these councils.",
		KeyThemes:   []string{"Watcher rebellion", "fallen angels", "Nephilim", "divine judgment", "Son of Man", "resurrection", "solar calendar", "strict monotheism", "final judgment"},
		Summary:     "The ONLY complete surviving text is in Ge'ez. Five sections: Watchers (1-36), Parables (37-71), Luminaries (72-82), Dream Visions (83-90), Epistle (91-108). Confirms supernatural interpretation of Genesis 6 as mainstream pre-Christian Jewish belief. Quoted authoritatively in Jude.",
	},
	{
		Name: "Jubilees", GeezName: "መጽሐፈ ኩፋሌ", Chapters: 50,
		DateBCE: "160-150 BCE", Category: "rewritten torah",
		QumranFound: true, QuotedInNT: false,
		NTRefs:      []string{"Galatians 3:19 'ordained by angels' echoes Jubilees angel-mediated Torah"},
		WhyExcluded: "Its 364-day solar calendar contradicted the rabbinic lunar calendar. Its strict Sabbath laws and angel theology were deemed incompatible with Roman Christianity.",
		KeyThemes:   []string{"364-day solar calendar", "angel revelation to Moses", "Sabbath sanctity", "appointed times", "jubilee cycles", "covenant faithfulness", "Watcher narrative expanded"},
		Summary:     "Retells Genesis through Exodus 19 as revealed by the Angel of the Presence to Moses on Sinai. Provides the most detailed ancient calendar system (364-day solar). Fifteen copies found at Qumran — more than many 'canonical' books. Preserves festival dates that predate rabbinic modifications.",
	},
	{
		Name: "1 Meqabyan", GeezName: "መቃብያን ቀዳማዊ", Chapters: 36,
		DateBCE: "unknown (possibly 2nd cent BCE)", Category: "historical",
		QumranFound: false, QuotedInNT: false,
		WhyExcluded: "Never circulated in Greek or Latin traditions. Unique to Ethiopian canon.",
		KeyThemes:   []string{"resistance to idolatry", "faithfulness under persecution", "divine deliverance"},
		Summary:     "NOT the same as Western Maccabees. Tells of three brothers (Meqabyan, Abiya, Senan) who resist a pagan king's demand to worship idols. Theme of faithful resistance to false worship.",
	},
	{
		Name: "2 Meqabyan", GeezName: "መቃብያን ካልዕ", Chapters: 22,
		DateBCE: "unknown", Category: "historical",
		QumranFound: false, QuotedInNT: false,
		WhyExcluded: "Unique to Ethiopian canon.",
		KeyThemes:   []string{"continued resistance narrative", "covenant faithfulness"},
		Summary:     "Continuation of the Meqabyan narrative.",
	},
	{
		Name: "3 Meqabyan", GeezName: "መቃብያን ሣልስ", Chapters: 9,
		DateBCE: "unknown", Category: "historical",
		QumranFound: false, QuotedInNT: false,
		WhyExcluded: "Unique to Ethiopian canon.",
		KeyThemes:   []string{"martyrdom", "divine vindication"},
		Summary:     "Final part of the Meqabyan trilogy.",
	},
	{
		Name: "Ascension of Isaiah", GeezName: "ዕርገተ ኢሳይያስ", Chapters: 11,
		DateBCE: "100 BCE - 200 CE (composite)", Category: "apocalyptic",
		QumranFound: false, QuotedInNT: false,
		NTRefs:      []string{"Hebrews 11:37 'sawn asunder' references Isaiah's martyrdom from this text"},
		WhyExcluded: "Deemed pseudepigraphical. Its vision of seven heavens and angelic hierarchy conflicted with simpler Western cosmology.",
		KeyThemes:   []string{"Isaiah's martyrdom", "seven heavens", "angelic worship", "Beloved descending through heavens", "corruption of the church prophesied"},
		Summary:     "Two parts: Martyrdom of Isaiah (Jewish, pre-Christian) and Vision of Isaiah (Christian expansion). The Jewish section preserves the tradition that Isaiah was sawn in two by Manasseh — referenced in Hebrews 11:37.",
	},
	{
		Name: "4 Baruch (Paralipomena of Jeremiah)", GeezName: "ባሮክ", Chapters: 9,
		DateBCE: "100-200 CE", Category: "prophetic expansion",
		QumranFound: false, QuotedInNT: false,
		WhyExcluded: "Not accepted by Western councils. Preserved in Ge'ez and some Greek manuscripts.",
		KeyThemes:   []string{"Jeremiah traditions", "exile theology", "divine faithfulness", "restoration hope"},
		Summary:     "Expands on the Jeremiah/Baruch tradition with additional narratives about the fall of Jerusalem and hope for restoration.",
	},
	{
		Name: "Shepherd of Hermas", GeezName: "ሄርማስ", Chapters: 114,
		DateBCE: "100-160 CE", Category: "apocalyptic/ethical",
		QumranFound: false, QuotedInNT: false,
		NTRefs:      []string{"Included in Codex Sinaiticus alongside NT books"},
		WhyExcluded: "Nearly made the Western canon — included in Codex Sinaiticus. Excluded at Muratorian Canon (170 CE) as 'too recent.' Its theology of post-baptismal repentance was controversial.",
		KeyThemes:   []string{"repentance", "ethical living", "angel of repentance", "tower/church metaphor", "simplicity of faith"},
		Summary:     "One of the most widely read early Christian texts. The Muratorian Fragment explicitly acknowledges its authority but excludes it for being 'recent.' Ethiopian church retained it. Its simple monotheistic ethics align with Torah principles.",
	},
	{
		Name: "Book of Jasher (Sefer HaYashar)", GeezName: "መጽሐፈ ጻድቅ", Chapters: 91,
		DateBCE: "disputed — references in Josh 10:13, 2 Sam 1:18 are ancient", Category: "historical narrative",
		QumranFound: false, QuotedInNT: false,
		NTRefs:      []string{"Referenced in Joshua 10:13 and 2 Samuel 1:18 as authoritative"},
		WhyExcluded: "The biblical text itself references this book as authoritative (Joshua 10:13). The surviving version's authenticity is debated, but the existence of an original Book of Jasher is confirmed by Scripture itself.",
		KeyThemes:   []string{"expanded Genesis narratives", "patriarchal history", "Nimrod", "Tower of Babel expansion", "Joseph narrative expansion"},
		Summary:     "Expands on the Genesis-Judges narrative with additional detail. Referenced twice in the Hebrew Bible as a known authoritative source. The Ethiopian tradition preserves a version.",
	},
	{
		Name: "Sirach (Ecclesiasticus)", GeezName: "ሲራክ", Chapters: 51,
		DateBCE: "180-175 BCE", Category: "wisdom",
		QumranFound: true, QuotedInNT: false,
		NTRefs:      []string{"James 1:19 echoes Sirach 5:11", "Matthew 6:12 echoes Sirach 28:2", "Matthew 11:28-30 echoes Sirach 51:23-27"},
		WhyExcluded: "Excluded by Protestants at Reformation. Jerome placed it in an appendix. Hebrew original found at Qumran and Cairo Genizah.",
		KeyThemes:   []string{"wisdom tradition", "Torah as wisdom", "creation theology", "practical ethics", "fear of God"},
		Summary:     "Wisdom literature written by a Torah-observant sage. Hebrew original confirmed by Dead Sea Scrolls. Strong Torah-centered theology. Excluded by Protestants despite being in the LXX and early church use.",
	},
	{
		Name: "Wisdom of Solomon", GeezName: "ጥበብ", Chapters: 19,
		DateBCE: "100 BCE - 50 CE", Category: "wisdom",
		QumranFound: false, QuotedInNT: false,
		NTRefs:      []string{"Romans 1:18-32 closely parallels Wisdom 13-15", "Hebrews 1:3 echoes Wisdom 7:26"},
		WhyExcluded: "Excluded by Protestants at Reformation despite heavy use by Paul and early church.",
		KeyThemes:   []string{"divine wisdom personified", "righteous suffering", "idolatry critique", "immortality of the righteous", "exodus theology"},
		Summary:     "Attributed to Solomon. Strong anti-idolatry polemic. Paul's letter to Romans shows extensive parallels. Its theology of the righteous sufferer connects to Isaiah 53.",
	},
	{
		Name: "Tobit", GeezName: "ቶቢት", Chapters: 14,
		DateBCE: "225-175 BCE", Category: "narrative",
		QumranFound: true, QuotedInNT: false,
		WhyExcluded: "Excluded by Protestants. Found at Qumran in both Aramaic and Hebrew.",
		KeyThemes:   []string{"angel Raphael", "prayer and fasting", "almsgiving", "faithful marriage", "diaspora faithfulness"},
		Summary:     "Narrative of Tobit and his son Tobias with the angel Raphael. Found at Qumran. Strong emphasis on Torah observance in exile, almsgiving, and angelic intervention.",
	},
	{
		Name: "Judith", GeezName: "ዮዲት", Chapters: 16,
		DateBCE: "150-100 BCE", Category: "narrative",
		QumranFound: false, QuotedInNT: false,
		WhyExcluded: "Excluded by Protestants at Reformation.",
		KeyThemes:   []string{"divine deliverance through the unexpected", "faithful woman as instrument of God", "prayer and fasting", "resistance to empire"},
		Summary:     "Story of Judith saving Israel from Holofernes. Emphasis on prayer, fasting, and God using the humble to defeat the powerful.",
	},
}
