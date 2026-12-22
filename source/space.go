package main

import "fmt"

// freeSpaceFn returns free bytes on the volume of path, or -1 when unknown.
var freeSpaceFn = freeSpace

// ensureSpace fails early, with a clear message, if the disk cannot hold need bytes.
func ensureSpace(dir string, need int64) error {
	free := freeSpaceFn(dir)
	if free < 0 || free >= need {
		return nil
	}
	return fmt.Errorf("אין מספיק מקום פנוי בדיסק. נדרשים כ-%.1f GB פנויים ויש רק %.1f GB. פנה מקום (למשל מחק קבצים מהכונן C) ונסה שוב", float64(need)/(1<<30), float64(free)/(1<<30))
}
