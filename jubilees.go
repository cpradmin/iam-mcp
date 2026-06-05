package main

// Book of Jubilees — "The Little Genesis"
// 15+ copies found at Qumran (more than Deuteronomy).
// Retells Genesis-Exodus as angel-mediated revelation to Moses on Sinai.
// Canonical only in Ethiopian Orthodox Tewahedo Church.

type JubileesTheme struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Passages    []JubileesPassage `json:"passages"`
	IAMRelevance string          `json:"iam_relevance"`
}

type JubileesPassage struct {
	Reference string `json:"reference"`
	Content   string `json:"content"`
	TorahRef  string `json:"torah_parallel,omitempty"`
	Framework string `json:"framework"`
}

var JubileesThemes = []JubileesTheme{
	{
		Name: "364-Day Solar Calendar",
		Description: "Jubilees establishes the 364-day solar calendar as the divinely ordained system, given by angels. This ensures every year begins on Wednesday (day 4, when luminaries were created) and festivals always fall on the same day. The lunar calendar is called a corruption.",
		IAMRelevance: "CRITICAL — The original appointed times (Lev 23) were calculated on this solar calendar. The rabbinic switch to a lunar calendar changed the dates of God's festivals. This is precisely the 'changing times and laws' that Daniel 7:25 warns about. Christmas and Easter replacing the biblical festivals is the same pattern at a larger scale.",
		Passages: []JubileesPassage{
			{Reference: "Jubilees 6:32-38", Content: "And command thou the children of Israel that they observe the years according to this reckoning — three hundred and sixty-four days, and these will constitute a complete year... And all those who observe it will not go wrong... There will be those who will assuredly make observations of the moon — how it disturbs the seasons", Framework: "calendar"},
			{Reference: "Jubilees 6:36-37", Content: "For there will be those who will observe the moon diligently... and all will be wrong as to the months and Sabbaths and feasts and jubilees", TorahRef: "Daniel 7:25", Framework: "calendar"},
		},
	},
	{
		Name: "Sabbath Sanctity",
		Description: "Jubilees presents the Sabbath as observed in heaven by angels before creation. It is not merely a command but a cosmic reality. The Sabbath was sanctified before Israel existed.",
		IAMRelevance: "Confirms Sabbath as creation ordinance (Genesis 2:2-3), not merely Sinai covenant. Angels keep Sabbath in heaven — it transcends Israel. The Sunday switch (Constantine, 321 CE) is a clear departure from this cosmic Sabbath.",
		Passages: []JubileesPassage{
			{Reference: "Jubilees 2:17-21", Content: "He gave us a great sign, the Sabbath day, that we should work six days, but keep Sabbath on the seventh day from all work... the Creator of all things blessed this day which He had created for a blessing and a sanctification and glory above all days", TorahRef: "Genesis 2:2-3", Framework: "sabbath"},
			{Reference: "Jubilees 2:30", Content: "The Creator of all things blessed it, but He did not sanctify all peoples and nations to keep Sabbath thereon, but Israel alone", TorahRef: "Exodus 31:13-17", Framework: "sabbath"},
			{Reference: "Jubilees 50:6-13", Content: "Six days shalt thou labour but on the seventh day is the Sabbath of the Lord your God. In it ye shall do no manner of work... whoever desecrates it shall surely die", TorahRef: "Exodus 35:2", Framework: "sabbath"},
		},
	},
	{
		Name: "Watcher Narrative Expanded",
		Description: "Jubilees retells the Watcher story from 1 Enoch within the framework of Genesis, adding details about Mastema (Satan figure) and the post-flood demons.",
		IAMRelevance: "Confirms supernatural reading of Genesis 6 within a Torah-retelling framework. Not just an apocalyptic text — this is presented as Mosaic revelation. The angel who narrates is the Angel of the Presence, the highest rank.",
		Passages: []JubileesPassage{
			{Reference: "Jubilees 4:15", Content: "In the second week of the tenth jubilee, Mahalalel took as his wife Dinah... And in his days the angels of the Lord descended on the earth, those who are named the Watchers, that they should instruct the children of men", TorahRef: "Genesis 6:1-4", Framework: "watcher"},
			{Reference: "Jubilees 5:1-3", Content: "And it came to pass when the children of men began to multiply... the angels of God saw them on a certain year of this jubilee that they were beautiful to look upon; and they took themselves wives of all whom they chose, and they bare to them sons and they were giants", TorahRef: "Genesis 6:1-4", Framework: "watcher"},
			{Reference: "Jubilees 10:1-13", Content: "And in the third week of this jubilee the unclean demons began to lead astray the children of the sons of Noah... And Mastema, the chief of the spirits, came and said: Lord, Creator, let some of them remain before me", Framework: "watcher"},
		},
	},
	{
		Name: "Festival Calendar",
		Description: "Jubilees provides exact dates for every major biblical festival and links them to patriarchal events — showing the appointed times were observed before Sinai.",
		IAMRelevance: "Establishes that Passover, Weeks/Shavuot, Tabernacles, and Day of Atonement were not innovations at Sinai but restorations of pre-existing divine appointments. This undermines the claim that 'the law was nailed to the cross' — these times predate the Mosaic covenant.",
		Passages: []JubileesPassage{
			{Reference: "Jubilees 6:17-19", Content: "And on the new moon of the first month... Noah made the passover for his own sons. And he celebrated the festival of the first fruits of the grain harvest", TorahRef: "Leviticus 23:5-14", Framework: "appointed_times"},
			{Reference: "Jubilees 16:20-31", Content: "And Abraham observed the feast of tabernacles... seven days he observed it in tents and called it the festival of the Lord", TorahRef: "Leviticus 23:34", Framework: "appointed_times"},
			{Reference: "Jubilees 18:18-19", Content: "Abraham observed the feast of the first-fruits of the harvest of wheat... And he sacrificed a sacrifice of thanksgiving to God", TorahRef: "Leviticus 23:15-21 (Shavuot)", Framework: "appointed_times"},
			{Reference: "Jubilees 34:18-19", Content: "For this reason it is ordained on the heavenly tables that the day of atonement should be observed on the tenth day of the seventh month", TorahRef: "Leviticus 23:27 (Yom Kippur)", Framework: "appointed_times"},
		},
	},
	{
		Name: "Strict Monotheism",
		Description: "Jubilees presents God as absolutely one. Angels are servants and messengers, never co-equal. The Angel of the Presence narrates on behalf of God but is clearly subordinate.",
		IAMRelevance: "Supports IAM's strict monotheism framework. No hint of Trinity in this pre-Christian Jewish text. God is ONE, angels serve, and the Messiah is expected as God's chosen servant — not as a co-equal divine person.",
		Passages: []JubileesPassage{
			{Reference: "Jubilees 1:27-28", Content: "And the Lord said unto the angel of the presence: Write for Moses from the beginning of creation till My sanctuary has been built among them for all eternity", Framework: "monotheism"},
			{Reference: "Jubilees 12:19-20", Content: "And he (Abraham) said: God Most High, Thou alone art my God. Thou hast created all things... there is no God beside Thee", TorahRef: "Deuteronomy 6:4 (Shema)", Framework: "monotheism"},
		},
	},
}
