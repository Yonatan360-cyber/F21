package main

type NokiaModel struct {
	Name   string   `json:"name"`
	Series string   `json:"series"`
	TA     []string `json:"ta"`
	Port   string   `json:"port"`
	Camera bool     `json:"camera"`
	FW     string   `json:"fw"`
}

// Models supported by Nokia Flash Studio (per its public page). Data only; no flashing happens here.
var nokiaModels = []NokiaModel{
	{"Nokia 3210 4G", "2024", []string{"TA-1618"}, "USB-C", true, "V11"},
	{"Nokia 235 4G", "2024", []string{"TA-1614"}, "USB-C", true, "V11"},
	{"Nokia 215 4G", "2024", []string{"TA-1619"}, "USB-C", false, "V11"},
	{"Nokia 225 4G", "2020", []string{"TA-1282", "TA-1316"}, "Micro-USB", true, "V13"},
	{"Nokia 215 4G", "2020", []string{"TA-1284", "TA-1308"}, "Micro-USB", false, "V13"},
}

var nokiaLinks = []Link{
	{"Nokia Flash Studio (האתר הרשמי של הכלי)", "כלי חינמי לצריבה ועריכה של Nokia 4G, כולל פרופיל כשר ודרייבר SPRD.", "https://nokiaflash-studio.pages.dev/", "nokia"},
	{"דיון בפורום מתמחים", "הודעת ההשקה, תגובות ודיווחי באגים.", "https://mitmachim.top/topic/104286/%D7%AA%D7%95%D7%9B%D7%A0%D7%94-%D7%A4%D7%A9%D7%95%D7%98%D7%94-%D7%9C%D7%A6%D7%A8%D7%99%D7%91%D7%AA-%D7%9B%D7%9C-%D7%9E%D7%9B%D7%A9%D7%99%D7%A8%D7%99-%D7%A0%D7%95%D7%A7%D7%99%D7%94-%D7%91%D7%A7%D7%9C%D7%99%D7%A7-%D7%A2%D7%9D-%D7%92%D7%99%D7%A8%D7%A1%D7%94-%D7%91%D7%94%D7%AA%D7%90%D7%9E%D7%94-%D7%90%D7%99%D7%A9%D7%99%D7%AA-%D7%92%D7%9D-%D7%A9%D7%A0%D7%AA-2024-2020-nokia-flash-studio/1", "nokia"},
	{"JHub: קטלוג מכשירים", "הקטלוג הכללי של JTech (כולל Nokia 3210 4G ו-6300 4G).", "https://hub.jtechforums.org/#phones/f21-pro", "nokia"},
}

func allowedURL(u string) bool {
	for _, l := range links {
		if l.URL == u {
			return true
		}
	}
	for _, l := range nokiaLinks {
		if l.URL == u {
			return true
		}
	}
	for _, it := range catalog {
		if it.Browser == u {
			return true
		}
	}
	return false
}
