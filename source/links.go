package main

type Link struct {
	Title string `json:"title"`
	Desc  string `json:"desc"`
	URL   string `json:"url"`
	Level string `json:"level"`
}

// Only these URLs can be opened from the UI.
var links = []Link{
	{"JTech: גרסה כשרה A.I.V ל-F21 Pro", "חנות כשרה, שירותי גוגל ללא חנות פתוחה, חסימת התקנת APK. דורשת בוטלואדר פתוח (לא חתומה).", "https://jtechforums.org/t/qin-f21-pro-kosher-rom/211", "medium"},
	{"JTech: גרסה כשרה אמריקאית", "חנות Aurora כשרה עם אפליקציות מאושרות, קובץ hosts חוסם.", "https://jtechforums.org/t/a-i-v-american-kosher-rom-for-qin-f21-pro/4299", "locked"},
	{"JTech: גרסה חתומה עם VoLTE וגוגל", "גרסת יצרן חתומה, בוטלואדר נעול, בלי צורך לפתוח. תומכת VoLTE בישראל.", "https://forums.jtechforums.org/t/firmware-for-the-f21-pro-israeli-volte-google-services-locked-bootloader/4850", "open"},
	{"JTech: מאגר גרסאות (qushcha.net)", "גרסאות מקוריות, מותאמות, כשרות וקבצי שחזור.", "https://forums.jtechforums.org/t/qin-f21-pro-firmware-hub/7318", "stock"},
	{"JTech: וריאנטים ובעיות חומרה", "מידע על אצוות חדשות של F21 Pro ושגיאות צריבה נפוצות.", "https://jtechforums.org/t/qin-f21-pro-hardware-and-firmware-variants/5277", "stock"},
	{"AshiVered: גרסאות גלובליות וכשרות", "גרסת Global (גוגל) והוראות. רוב הגרסאות שם דורשות בוטלואדר פתוח.", "https://github.com/AshiVered/Android-custom-ROMs/blob/main/README.md", "open"},
}
