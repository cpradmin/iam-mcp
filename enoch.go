package main

// 1 Enoch — Complete structural analysis
// The ONLY surviving complete text is in Ge'ez (Ethiopian).
// Aramaic fragments found at Qumran (4QEnoch) confirm its pre-Christian origin.
// Quoted as scripture by Jude (1:14-15) and referenced throughout the NT.

type EnochSection struct {
	Name        string        `json:"name"`
	Chapters    string        `json:"chapters"`
	DateBCE     string        `json:"date_composed"`
	QumranAttested bool       `json:"qumran_attested"`
	Summary     string        `json:"summary"`
	KeyPassages []EnochPassage `json:"key_passages"`
	IAMRelevance string       `json:"iam_relevance"`
}

type EnochPassage struct {
	Reference   string `json:"reference"`
	Content     string `json:"content"`
	NTParallel  string `json:"nt_parallel,omitempty"`
	Framework   string `json:"framework"` // watcher, monotheism, resurrection, calendar, judgment
}

var EnochSections = []EnochSection{
	{
		Name: "Book of Watchers", Chapters: "1-36", DateBCE: "300-200 BCE",
		QumranAttested: true,
		Summary: "The foundational Watcher narrative. Details the rebellion of 200 angels (Watchers) who descended on Mount Hermon, took human wives, and produced the Nephilim. Teaches forbidden knowledge (weapons, sorcery, cosmetics, astrology). Azazel is bound and imprisoned. Enoch intercedes but is told their judgment is final.",
		IAMRelevance: "CRITICAL — This is the FULL narrative that Genesis 6:1-4 only summarizes. The LXX, DSS, and Targums all confirm the supernatural reading. The 'sons of Seth' interpretation is a late invention (4th century CE) designed to suppress angel theology. Ethiopia preserving this as canonical scripture validates the IAM Watcher framework.",
		KeyPassages: []EnochPassage{
			{Reference: "1 Enoch 1:9", Content: "Behold, He comes with ten thousands of His saints, to execute judgment upon all", NTParallel: "Jude 1:14-15 — direct quotation", Framework: "judgment"},
			{Reference: "1 Enoch 6:1-8", Content: "And it came to pass when the children of men had multiplied... the angels, the children of heaven, saw and lusted after them... And they were in all two hundred who descended in the days of Jared on the summit of Mount Hermon", NTParallel: "Jude 1:6 'angels who did not keep their proper domain'", Framework: "watcher"},
			{Reference: "1 Enoch 7:1-6", Content: "They took wives for themselves... they became pregnant and bore great giants whose height was three thousand ells. They consumed all the food... and began to sin against birds and beasts and reptiles and fish", NTParallel: "Genesis 6:4 'Nephilim were on the earth'", Framework: "watcher"},
			{Reference: "1 Enoch 8:1-3", Content: "Azazel taught men to make swords, knives, shields, breastplates... the beautifying of the eyelids, costly stones... the use of antimony and eye-shadow", Framework: "watcher"},
			{Reference: "1 Enoch 9:1-11", Content: "Then Michael, Uriel, Raphael, and Gabriel looked down from the sanctuary of heaven upon the earth and saw much blood being shed, and all lawlessness being wrought", NTParallel: "Revelation 8:2 'seven angels who stand before God'", Framework: "monotheism"},
			{Reference: "1 Enoch 10:4-6", Content: "Bind Azazel hand and foot, and cast him into the darkness... cover him with darkness, let him abide there forever", NTParallel: "Revelation 20:1-3 angel binds Satan in the abyss", Framework: "judgment"},
			{Reference: "1 Enoch 10:12", Content: "Bind them fast for seventy generations in the valleys of the earth, till the day of their judgment", NTParallel: "2 Peter 2:4 'cast them down to Tartarus, reserved for judgment'", Framework: "judgment"},
			{Reference: "1 Enoch 15:2-7", Content: "You were in heaven, but all the mysteries had not yet been revealed to you... You were holy spirits, living the eternal life, and you defiled yourselves with the blood of women", Framework: "watcher"},
		},
	},
	{
		Name: "Parables (Similitudes) of Enoch", Chapters: "37-71", DateBCE: "100-1 BCE",
		QumranAttested: false, // Not found at Qumran — debated dating
		Summary: "Three parables revealing the Son of Man, the Elect One, and the Head of Days. The most explicitly messianic section. Describes the pre-existent Son of Man who will judge the powerful and vindicate the righteous. Strong monotheism — all authority flows from the 'Head of Days' (Ancient of Days/YHWH).",
		IAMRelevance: "Reveals pre-Christian Jewish messianic expectations. The 'Son of Man' title Jesus uses for himself maps directly to this text. Shows that Second Temple Judaism expected a human-appearing messianic figure who would judge — but this figure is subordinate to the Head of Days (YHWH), supporting strict monotheism against later Trinity formulations.",
		KeyPassages: []EnochPassage{
			{Reference: "1 Enoch 46:1-3", Content: "And there I saw One who had a Head of Days, and His head was white like wool, and with Him was another being whose countenance had the appearance of a man... This is the Son of Man who has righteousness", NTParallel: "Daniel 7:13-14, Matthew 26:64, Revelation 1:14", Framework: "monotheism"},
			{Reference: "1 Enoch 48:2-6", Content: "Before the sun and the signs were created, before the stars of heaven were made, His name was named before the Lord of Spirits... He shall be a staff to the righteous", NTParallel: "John 17:5 'glory I had with you before the world existed'", Framework: "monotheism"},
			{Reference: "1 Enoch 51:1-2", Content: "In those days shall the earth give back that which has been entrusted to it, and Sheol also shall give back that which it has received, and hell shall give back that which it owes. He shall choose the righteous and holy from among them", NTParallel: "Revelation 20:13 'death and Hades gave up the dead'", Framework: "resurrection"},
			{Reference: "1 Enoch 62:5", Content: "Pain shall seize them when they see that Son of Man sitting on the throne of his glory", NTParallel: "Matthew 25:31 'Son of Man comes in glory, sits on his throne'", Framework: "judgment"},
		},
	},
	{
		Name: "Astronomical Book (Book of Luminaries)", Chapters: "72-82", DateBCE: "300-200 BCE",
		QumranAttested: true,
		Summary: "Detailed astronomical and calendrical system revealed to Enoch by the angel Uriel. Establishes the 364-day solar calendar as the divinely ordained system. The lunar calendar is called 'error.' This calendar ensures Sabbaths and festivals always fall on the same day of the week.",
		IAMRelevance: "CRITICAL for appointed times restoration. The 364-day solar calendar (also found in Jubilees and DSS) predates the rabbinic lunar calendar. Festivals in Leviticus 23 were originally calculated on this system. The switch to lunar reckoning is itself a form of corruption — changing God's appointed times (Daniel 7:25 'think to change times and laws').",
		KeyPassages: []EnochPassage{
			{Reference: "1 Enoch 72:1", Content: "The book of the courses of the luminaries of heaven... as the angel Uriel who was with me showed me", Framework: "calendar"},
			{Reference: "1 Enoch 74:12", Content: "The sun and stars bring in all the years exactly, so that they do not advance or delay their position by a single day unto eternity; but complete the years with perfect justice in 364 days", Framework: "calendar"},
			{Reference: "1 Enoch 75:2", Content: "And the leaders of the heads of the thousands, who are placed over the whole creation and over all the stars, have also to do with the four intercalary days", Framework: "calendar"},
			{Reference: "1 Enoch 82:4-6", Content: "Blessed are all the righteous... who walk in the way of righteousness and sin not as the sinners in the reckoning of all their days", NTParallel: "Daniel 7:25 'think to change times and laws'", Framework: "calendar"},
		},
	},
	{
		Name: "Dream Visions", Chapters: "83-90", DateBCE: "165-160 BCE",
		QumranAttested: true,
		Summary: "Two vision-dreams. The first: a vision of the flood. The second: the 'Animal Apocalypse' — entire biblical history retold as animals (Israel = sheep, gentiles = various beasts, angels = stars/men). Traces history from Adam through the Maccabean period. The 70 shepherds (angels) who mismanage Israel's punishment are judged.",
		IAMRelevance: "The Animal Apocalypse provides a theological framework for understanding how angelic stewardship went wrong — directly relevant to corruption detection. The 70 shepherds who exceed their mandate parallel the pattern of religious authorities exceeding divine instructions.",
		KeyPassages: []EnochPassage{
			{Reference: "1 Enoch 89:59", Content: "He called seventy shepherds, and cast those sheep to them that they might pasture them... I will deliver them into the hand of the lions and tigers", Framework: "judgment"},
			{Reference: "1 Enoch 90:20-27", Content: "I saw till a throne was erected in the pleasant land, and the Lord of the sheep sat Himself thereon... all that had been destroyed and dispersed... were brought back", NTParallel: "Matthew 25:31-32 sheep/goat judgment", Framework: "judgment"},
		},
	},
	{
		Name: "Epistle of Enoch", Chapters: "91-108", DateBCE: "170-100 BCE",
		QumranAttested: true,
		Summary: "Enoch's letter to future generations. Contains the 'Apocalypse of Weeks' (91:12-17, 93:1-10) — a 10-week scheme of world history. Woes against the wealthy oppressors. Promise of resurrection for the righteous. The righteous dead 'will rise from their sleep.'",
		IAMRelevance: "Explicit resurrection theology — the righteous dead SLEEP and RISE, not 'go to heaven as immortal souls.' This directly supports the IAM bodily resurrection framework against the Platonic immortal soul doctrine that entered Christianity via Greek philosophy.",
		KeyPassages: []EnochPassage{
			{Reference: "1 Enoch 91:10", Content: "And the righteous shall arise from their sleep, and wisdom shall arise and be given unto them", NTParallel: "1 Thessalonians 4:14 'those who sleep in Jesus, God will bring with Him'", Framework: "resurrection"},
			{Reference: "1 Enoch 92:3", Content: "The righteous one shall arise from sleep, shall arise and walk in the paths of righteousness", NTParallel: "Daniel 12:2 'many who sleep in the dust shall awake'", Framework: "resurrection"},
			{Reference: "1 Enoch 102:4-5", Content: "Fear not, ye souls of the righteous... your souls will not go into Sheol at death, but shall live a great life", Framework: "resurrection"},
			{Reference: "1 Enoch 108:11-13", Content: "I will bring forth in shining light those who have loved My holy name, and I will seat each on the throne of his honour", NTParallel: "Revelation 3:21 'I will grant to sit with Me on My throne'", Framework: "resurrection"},
		},
	},
}
