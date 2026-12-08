package main

// Ethiopian Orthodox Tewahedo Church — Theological Positions
// The oldest continuous Christian tradition with deep Jewish roots.
// Their practices often align more closely with biblical originals
// than Western Christianity — providing independent validation
// for IAM's corruption detection framework.

type TewahedoPosition struct {
	Topic       string `json:"topic"`
	Position    string `json:"position"`
	BiblicalBasis string `json:"biblical_basis"`
	WesternContrast string `json:"western_contrast"`
	IAMAlignment string `json:"iam_alignment"`
}

var TewahedoTheology = []TewahedoPosition{
	{
		Topic: "Sabbath Observance",
		Position: "The Ethiopian church observes BOTH Saturday (Sabbath) and Sunday (Lord's Day). Saturday remains the original Sabbath; Sunday commemorates the resurrection. They never abandoned Saturday.",
		BiblicalBasis: "Genesis 2:2-3, Exodus 20:8-11, Luke 23:56 'they rested on the Sabbath according to the commandment'",
		WesternContrast: "Western Christianity abandoned Saturday Sabbath entirely after Constantine's Sunday decree (321 CE). The Ethiopian church, isolated from Rome by geography and politics, never received this change.",
		IAMAlignment: "STRONG — IAM identifies Sunday replacement of Sabbath as a post-biblical corruption (Constantine 321 CE). Ethiopia independently preserving Saturday Sabbath validates this analysis.",
	},
	{
		Topic: "Dietary Laws",
		Position: "The Ethiopian church maintains strict dietary laws closely aligned with Leviticus 11 — no pork, no shellfish, no blood consumption. Fasting (vegan) up to 250 days per year.",
		BiblicalBasis: "Leviticus 11, Deuteronomy 14, Acts 15:20 'abstain from blood'",
		WesternContrast: "Western Christianity largely abandoned dietary laws, citing Mark 7:19 and Acts 10 — but those passages address ritual purity and gentile inclusion, not food laws themselves.",
		IAMAlignment: "STRONG — The persistence of Levitical dietary observance in the oldest Christian tradition suggests these laws were never intended to be abolished. The 'all foods clean' interpretation is a later development.",
	},
	{
		Topic: "Circumcision",
		Position: "Ethiopian Christians practice circumcision on the 8th day as a cultural/religious practice, citing the Abrahamic covenant (Genesis 17). This is distinct from the Pauline debate about circumcision for gentile converts.",
		BiblicalBasis: "Genesis 17:10-14, Luke 2:21 (Jesus circumcised on 8th day)",
		WesternContrast: "Western Christianity abandoned circumcision entirely after the apostolic council (Acts 15), though Jesus and all apostles were circumcised.",
		IAMAlignment: "MODERATE — Shows continuity with Abrahamic covenant practices that Western Christianity severed.",
	},
	{
		Topic: "Christology (Nature of Christ)",
		Position: "Miaphysite — one united divine-human nature (not two separate natures as in Chalcedonian definition, not one nature replacing another as in Monophysitism). Christ's divinity and humanity are united 'without confusion, without mixture, without separation.'",
		BiblicalBasis: "John 1:14 'the Word became flesh' — one unified action, not two natures existing side by side",
		WesternContrast: "Chalcedonian Christianity (Roman Catholic, Protestant, Eastern Orthodox) teaches two distinct natures. Ethiopia rejected the Council of Chalcedon (451 CE) and was labeled 'heretical' — but their position may be closer to the original apostolic understanding.",
		IAMAlignment: "NOTABLE — While IAM focuses on monotheism (one God, not Trinity), the Tewahedo Miaphysite position is actually more internally consistent with strict monotheism than the Chalcedonian two-natures doctrine which edges toward separating the human and divine.",
	},
	{
		Topic: "Ark of the Covenant",
		Position: "The Ethiopian church claims to possess the Ark of the Covenant at Aksum (Church of Our Lady Mary of Zion). Every Ethiopian church has a replica (tabot) in its holy of holies. The Ark tradition shapes their entire worship structure.",
		BiblicalBasis: "1 Kings 10 (Queen of Sheba), Ethiopian tradition (Kebra Nagast) traces the Ark's journey from Solomon to Ethiopia via Menelik I",
		WesternContrast: "Western tradition considers the Ark lost after the Babylonian exile. The Ethiopian claim is neither provable nor disprovable — the Ark is never shown publicly.",
		IAMAlignment: "CONTEXTUAL — The tabot tradition preserves a temple-oriented worship structure that connects to the Levitical system. Whether or not they have the actual Ark, their worship architecture preserves patterns the Western church lost.",
	},
	{
		Topic: "Canon Scope",
		Position: "81 books (broader canon includes 1 Enoch, Jubilees, Shepherd of Hermas, Ascension of Isaiah, 1-3 Meqabyan, and others). Their canon was never reduced by Protestant Reformation or Roman Catholic counter-councils.",
		BiblicalBasis: "Jude 1:14-15 treats 1 Enoch as authoritative prophecy. Joshua 10:13 references Book of Jasher. The early church widely read Shepherd of Hermas (included in Codex Sinaiticus).",
		WesternContrast: "Protestant canon: 66 books (1520s, Luther). Catholic canon: 73 books (Council of Trent, 1546). Ethiopian canon: 81 books (never reduced). The 'extra' books were not added by Ethiopia — they were removed by the West.",
		IAMAlignment: "CRITICAL — IAM's methodology requires examining ALL available ancient sources. The Ethiopian canon preserves texts that Western Christianity deleted — texts which often contradict the very doctrines that motivated their exclusion. This is the definition of doctrinal corruption: removing evidence that contradicts your position.",
	},
	{
		Topic: "God is One (Monotheism)",
		Position: "The Ethiopian church affirms Trinity but with a strong emphasis on divine unity that is closer to Jewish monotheism than Western Trinitarian theology. The Ge'ez liturgy emphasizes 'One God' repeatedly.",
		BiblicalBasis: "Deuteronomy 6:4 (Shema), Mark 12:29 (Jesus affirms the Shema as the greatest commandment)",
		WesternContrast: "Western Trinitarian theology (Nicaea 325 CE, Constantinople 381 CE) emphasizes three distinct persons. Ethiopian theology, while technically Trinitarian, functionally operates much closer to strict monotheism in practice and liturgy.",
		IAMAlignment: "PARTIAL — Ethiopia's Trinity is 'softer' than the Western formulation and closer to the biblical emphasis on God's absolute oneness. Their Miaphysite Christology (one united nature) avoids the sharp person-distinctions that created the Western Trinity debates.",
	},
	{
		Topic: "Death and Resurrection",
		Position: "Strong emphasis on bodily resurrection. The dead 'sleep' awaiting resurrection. Prayer for the dead is practiced (intercession), but the emphasis is on future resurrection, not immediate heavenly existence.",
		BiblicalBasis: "Daniel 12:2, 1 Thessalonians 4:13-16, 1 Enoch 91:10 'the righteous shall arise from their sleep'",
		WesternContrast: "Western Christianity (especially post-medieval) emphasizes immediate heaven/hell at death. The 'sleep' metaphor is de-emphasized. The Ethiopian tradition's preservation of 1 Enoch keeps the 'sleep until resurrection' theology front and center.",
		IAMAlignment: "STRONG — IAM identifies the immortal soul doctrine as a Platonic Greek corruption imported into Christianity. Ethiopian theology, grounded in 1 Enoch's explicit 'arise from sleep' language, independently preserves the biblical death-as-sleep model.",
	},
	{
		Topic: "Eschatology and Day of YHWH",
		Position: "Ethiopian eschatology emphasizes: (1) bodily resurrection of ALL the dead, (2) a final judgment presided over by the Son of Man (1 Enoch 62), (3) cosmic destruction of evil including the fallen Watchers (1 Enoch 10), (4) restoration of the earth — not escape to heaven. The Ge'ez Enoch provides the most detailed pre-Christian eschatological framework in any canonical text, including the 'Apocalypse of Weeks' (1 Enoch 91-93) which divides history into ten periods culminating in the eternal judgment.",
		BiblicalBasis: "1 Enoch 51:1-2 (earth/Sheol give back the dead), 1 Enoch 62:5 (Son of Man on judgment throne), 1 Enoch 91:12-17 (Apocalypse of Weeks), Daniel 12:2, Isaiah 24-27 (Little Apocalypse), Joel 2:30-32 (Day of YHWH signs), Zephaniah 1:14-18 (great Day of YHWH)",
		WesternContrast: "Western Christianity developed (1) the 'rapture' doctrine (19th century, Darby/Scofield — no ancient basis), (2) immediate heaven/hell at death rather than resurrection, (3) disembodied eternal existence rather than restored earth. The Ethiopian framework — grounded in 1 Enoch — preserves the ancient Hebrew pattern: the faithful REMAIN, the earth is RENEWED, the dead RISE in bodies.",
		IAMAlignment: "STRONG — IAM's eschatology aligns with the Ethiopian/Enochic framework: covenant judgment (Isaiah 24:5 — earth judged for Torah violation), bodily resurrection (Daniel 12:2, 1 Enoch 91:10), Day of YHWH tied to appointed times (Yom Teruah/Yom Kippur as prophetic types), and NO rapture escape. The Ethiopian preservation of 1 Enoch's eschatology provides the fullest ancient witness to the end-times pattern that Western Christianity lost.",
	},
}
