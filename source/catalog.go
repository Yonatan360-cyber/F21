package main

// Item is one downloadable thing in the built-in library.
// Hashes and links come from the public JHub catalog (hub.jtechforums.org)
// and the community GitHub releases it references. A hash match proves the
// file is exactly the listed file; it is NOT a security or kashrut certificate.
type Item struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"` // rom | image | tool | driver
	Title     string   `json:"title"`
	Desc      string   `json:"desc"`
	Level     string   `json:"level"` // locked | medium | open | stock  (guessed from the file name)
	File      string   `json:"file"`
	URLs      []string `json:"urls"`    // direct download links, tried in order
	Browser   string   `json:"browser"` // manual page when no direct link works
	SHA256    string   `json:"sha256"`
	Size      int64    `json:"size"`
	Variant   string   `json:"variant"`   // "", "32", "64"
	Partition string   `json:"partition"` // for kind=image: target partition
}

const (
	hubDL = "https://hub.jtechforums.org/dl/"
	ghRel = "https://github.com/Noochtech/awesome-qin-f21-pro/releases/download/"
)

var catalog = []Item{
	// ---- tools & drivers
	{ID: "sptool", Kind: "tool", Title: "SP Flash Tool v5", Desc: "כלי הצריבה הרשמי של MediaTek. התוכנה משתמשת בו מאחורי הקלעים.", File: "SP_Flash_Tool_V5.zip",
		URLs:   []string{ghRel + "tools/SP_Flash_Tool_V5.zip", hubDL + "78088615876be88c304f27460935a6edacc1eb8c50ce98f0c1c28387778a3e2c"},
		SHA256: "78088615876be88c304f27460935a6edacc1eb8c50ce98f0c1c28387778a3e2c"},
	{ID: "mtkdriver", Kind: "driver", Title: "דרייבר MediaTek (VCOM)", Desc: "מאפשר למחשב לזהות את הטלפון במצב צריבה. ההתקנה מבקשת הרשאת מנהל.", File: "driver_auto_installer_exe_v5.1632.00.zip",
		URLs:    []string{hubDL + "160a760fd7b6ede492384663dda63cca5cac43ba85a998b2ef4a5ab5cf42709f"},
		Browser: "https://drive.google.com/file/d/1gHcu29Q_Gt2d996XylbsZM1Ix5LPeekh/view",
		SHA256:  "160a760fd7b6ede492384663dda63cca5cac43ba85a998b2ef4a5ab5cf42709f", Size: 9279450},

	// ---- stock / restore
	{ID: "stock111zip", Kind: "rom", Level: "stock", Title: "מקורי 1.1.1", Desc: "גרסת יצרן 1.1.1. הבסיס שעליו בנויות רוב הגרסאות המותאמות.", File: "f21_pro_1.1.1.zip",
		URLs: []string{hubDL + "082eebe18211c02959d7f734a29a28a4dc958429fa89e3b4f42f2802777da9ea"}, Browser: "https://drive.google.com/file/d/1sedbaxYNJiJMqHVkGHjQU_QZiHOK4rRW/view",
		SHA256: "082eebe18211c02959d7f734a29a28a4dc958429fa89e3b4f42f2802777da9ea", Size: 615942229},
	{ID: "stock111rar", Kind: "rom", Level: "stock", Title: "מקורי 1.1.1 (RAR, מראה GitHub)", Desc: "אותה גרסה, מקור הורדה חלופי.", File: "v1-f21_pro_1.1.1.rar",
		URLs:   []string{ghRel + "v1_Original_F21_Pro/v1-f21_pro_1.1.1.rar", hubDL + "8c7ddc21a9da92eb97564cbca8814985fc29384d29039b32cf51a24fa0b20075"},
		SHA256: "8c7ddc21a9da92eb97564cbca8814985fc29384d29039b32cf51a24fa0b20075"},
	{ID: "stock216", Kind: "rom", Level: "stock", Title: "מקורי 2.1.6 (4GB/64GB)", Desc: "גרסת יצרן 2.1.6 לדגם 4GB/64GB בלבד.", File: "fw_f21pro_v.2.1.6_4-64gb.7z", Variant: "64",
		URLs: []string{hubDL + "3dc3e117c0b1aed5b55321e4a39555f46aea37b7a5e24c396828e528daf5a23e"}, Browser: "https://drive.google.com/file/d/1sT9sSPNnQZhLDbtJRGeI07taVfQSbgCd/view",
		SHA256: "3dc3e117c0b1aed5b55321e4a39555f46aea37b7a5e24c396828e528daf5a23e", Size: 923050342},
	{ID: "restore108zip", Kind: "rom", Level: "stock", Title: "שחזור 1.0.8 (SP Flash)", Desc: "חבילת שחזור לטלפון שלא נדלק.", File: "spflash-f21pro-restore-1.0.8.zip",
		URLs: []string{hubDL + "26b5c4ce8ef82e5348753f91b3b4b047d401d0cae3fc8264f29a28442f5d8032"}, Browser: "https://drive.google.com/file/d/1FjvYF8HPBXEAXTkyhbGs0_3cVAOjjj19/view",
		SHA256: "26b5c4ce8ef82e5348753f91b3b4b047d401d0cae3fc8264f29a28442f5d8032", Size: 1309044407},
	{ID: "restore108rar", Kind: "rom", Level: "stock", Title: "שחזור 1.0.8 (RAR, מראה GitHub)", Desc: "אותה חבילת שחזור, מקור חלופי.", File: "v1-spflash-f21pro-restore-1.0.8.rar",
		URLs:   []string{ghRel + "v1_Original_F21_Pro/v1-spflash-f21pro-restore-1.0.8.rar", hubDL + "20577076943efcab62a26a05a7e5de3700b147bdc631284a15b1d7a08aeb1997"},
		SHA256: "20577076943efcab62a26a05a7e5de3700b147bdc631284a15b1d7a08aeb1997"},

	// ---- kosher (A.I.V)
	{ID: "aivkosher7z", Kind: "rom", Level: "medium", Title: "A.I.V כשר", Desc: "לפי תיאור המפתח: חנות כשרה, שירותי Google בלי חנות Play פתוחה, התקנת APK חסומה. דורשת בוטלואדר פתוח.", File: "f21_a.i.v._kosher.7z",
		URLs: []string{hubDL + "118cbd335d3b6c47882aa09eb3a15004bf2519b104b2d91f789c1e94411587f3"}, Browser: "https://drive.google.com/file/d/1T9pnlPNKXD8Oe4ONi9CvUT5JGZXQBys1/view",
		SHA256: "118cbd335d3b6c47882aa09eb3a15004bf2519b104b2d91f789c1e94411587f3", Size: 769607237},
	{ID: "aivkosherrar", Kind: "rom", Level: "medium", Title: "A.I.V כשר (RAR, מראה GitHub)", Desc: "אותה גרסה, מקור חלופי.", File: "v1-f21_a.i.v._kosher.rar",
		URLs:   []string{ghRel + "v1_Original_F21_Pro/v1-f21_a.i.v._kosher.rar", hubDL + "e50b4ec00340dd35290b296466f97c364db443aeff4d8d8646288cf0936dac4f"},
		SHA256: "e50b4ec00340dd35290b296466f97c364db443aeff4d8d8646288cf0936dac4f"},

	// ---- custom 1.1.1
	{ID: "tripleu", Kind: "rom", Level: "open", Title: "TripleU Edition 1.1.1", Desc: "מהדורה מותאמת של 1.1.1 מהקהילה (רמת הסינון לא מצוינת בקטלוג).", File: "v1-f21_f21-pro_1.1.1_tripleu-edition.rar",
		URLs:   []string{ghRel + "v1_Original_F21_Pro/v1-f21_f21-pro_1.1.1_tripleu-edition.rar", hubDL + "8fc8552277d9a1b16739e9d6bdd7ff799df80027af23087d276600c27491ee33"},
		SHA256: "8fc8552277d9a1b16739e9d6bdd7ff799df80027af23087d276600c27491ee33"},

	// ---- super-only images (applied on top of any base package)
	{ID: "superglobalrar", Kind: "image", Partition: "super", Level: "open", Title: "Global (Google + רב-לשוני), super בלבד", Desc: "תמונת מערכת בלבד. נצרבת על חבילת בסיס (למשל מקורי 1.1.1).", File: "v1-super_only_f21pro_global_.google.multilanguage.rar",
		URLs:   []string{ghRel + "v1_Original_F21_Pro/v1-super_only_f21pro_global_.google.multilanguage.rar", hubDL + "07d4c7e4448b8cef495a25d33f755b650c30fbe4b37656efe6cdf8dc072cad8c"},
		SHA256: "07d4c7e4448b8cef495a25d33f755b650c30fbe4b37656efe6cdf8dc072cad8c"},
	{ID: "superaivglobal", Kind: "image", Partition: "super", Level: "open", Title: "A.I.V Global עם services.jar מתוקן (super)", Desc: "תמונת מערכת בלבד עם Google. נצרבת על חבילת בסיס.", File: "A.I.V._Global_Patched-Services-Jar_SUPER.img",
		URLs: []string{hubDL + "970c36b686328a9500fd812cfe5f64d5238467f0e5bb2d39677409bbb69ff328"}, Browser: "https://drive.google.com/file/d/1B_Yu8hPqlbN-sQnrRjt77JRrG4bcb5Yj/view",
		SHA256: "970c36b686328a9500fd812cfe5f64d5238467f0e5bb2d39677409bbb69ff328", Size: 2061034160},
	{ID: "superlineage", Kind: "image", Partition: "super", Level: "open", Title: "LineageOS 21 (super, ניסיוני)", Desc: "גרסת LineageOS לא רשמית עם Google. לטכנאים: לא נבדקה, דורשת בוטלואדר פתוח.", File: "F21PRO_SUPER-lineage-21.0-20251014-UNOFFICIAL-dumb_gapps30-signed.img",
		URLs: []string{hubDL + "823bb27b7e14e787876629307157ab4fc2a668bbb7023d062c84da4dd4f2add9"}, Browser: "https://drive.google.com/file/d/1vLLl8s_XWbYEfUMK-LbAl1uyYjK5GOr2/view",
		SHA256: "823bb27b7e14e787876629307157ab4fc2a668bbb7023d062c84da4dd4f2add9", Size: 2958291680},
	{ID: "superstock33", Kind: "image", Partition: "super", Level: "stock", Title: "super מקורי 33.2.1", Desc: "תמונת super מקורית (4GB).", File: "super-f21-pro-33.2.1.bin",
		URLs: []string{hubDL + "e3ed3ebded0263f0aedbda594fd923e7c7658dd86d5abbe4bf3a805aa8ae2cfc"}, Browser: "https://drive.google.com/file/d/1-eMRwMdem9Wv5CSk6uAK89WaqjeL0OBz/view",
		SHA256: "e3ed3ebded0263f0aedbda594fd923e7c7658dd86d5abbe4bf3a805aa8ae2cfc", Size: 4294967296},
}

func findItem(id string) *Item {
	for i := range catalog {
		if catalog[i].ID == id {
			return &catalog[i]
		}
	}
	return nil
}
