package main

import (
	"path/filepath"
	"strings"
)

// Package "kinds" guessed from names. The guess only drives warnings.
const (
	KindOpen    = "open"   // Google / global / custom open ROM
	KindKosher  = "kosher" // filtered / kosher ROM (locked or medium)
	KindStock   = "stock"  // original / recovery
	KindUnknown = "unknown"
)

var openWords = []string{"gapps", "google", "global", "multilang", "multi-lang", "lineage", "gsi", "twrp", "unlocked", "cracked", "open", "magisk", "root"}
var kosherWords = []string{"kosher", "כשר", "filter", "kosherqin", "k-mobile", "kmobile", "kfilter"}
var stockWords = []string{"stock", "original", "recovery", "unbrick", "brick", "factory", "chinese", "_cn", "-cn"}

// Classify guesses the kind of a package from its folder/zip/project names.
func Classify(scatterPath, project string) string {
	parts := []string{project}
	p := filepath.Clean(scatterPath)
	for i := 0; i < 4; i++ {
		parts = append(parts, filepath.Base(p))
		p = filepath.Dir(p)
	}
	h := strings.ToLower(strings.Join(parts, " "))
	has := func(ws []string) bool {
		for _, w := range ws {
			if strings.Contains(h, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has(kosherWords):
		return KindKosher
	case has(openWords):
		return KindOpen
	case has(stockWords):
		return KindStock
	}
	return KindUnknown
}

// LevelMismatch returns a warning when the chosen level and the guessed kind clash.
// chosen: locked | medium | open | stock
func LevelMismatch(chosen, kind string) string {
	switch chosen {
	case "locked", "medium":
		if kind == KindOpen {
			return "בחרת גרסה כשרה, אבל שם החבילה נראה כמו גרסה פתוחה (Google / גלובלית / מותאמת). צריבה שלה תפתח את הטלפון."
		}
		if kind == KindStock {
			return "בחרת גרסה כשרה, אבל החבילה נראית כמו גרסת יצרן מקורית (לא כשרה)."
		}
	case "open":
		if kind == KindKosher {
			return "בחרת גרסה רגילה, אבל שם החבילה נראה כמו גרסה כשרה (חסומה)."
		}
	case "stock":
		if kind == KindKosher {
			return "בחרת גרסת יצרן מקורית, אבל שם החבילה נראה כמו גרסה כשרה."
		}
	}
	return ""
}
