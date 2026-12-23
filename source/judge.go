package main

import (
	"regexp"
	"strings"
	"sync"
)

// flashJudge decides from the flash tool's exit code and output whether the
// flash really succeeded. It is safe for concurrent use.
type flashJudge struct {
	mu         sync.Mutex
	errAfterOK bool // an error line appeared after the latest success marker
	sawOK      bool
}

var (
	errLine  = regexp.MustCompile(`(?i)\b(error|errors|fail|failed|failure)\b|status_[a-z_]*(fail|err)`)
	zeroErr  = regexp.MustCompile(`(?i)(no\s+errors?|errors?\s*(code)?\s*[:=]?\s*(0x)?0+\b)`)
	okMarker = []string{"download succeeded", "download ok", "download success", "all command exec done", "format succeeded"}
)

func (j *flashJudge) observe(line string) {
	low := strings.ToLower(line)
	j.mu.Lock()
	defer j.mu.Unlock()
	for _, m := range okMarker {
		if strings.Contains(low, m) {
			j.sawOK, j.errAfterOK = true, false
			return
		}
	}
	if errLine.MatchString(line) && !zeroErr.MatchString(line) {
		j.errAfterOK = true
	}
}

// ok reports success: the process exited cleanly and no error followed the
// last success marker (an error before it is treated as a retry).
func (j *flashJudge) ok(exitErr error) bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return exitErr == nil && !j.errAfterOK
}

// confirmed reports whether the tool explicitly said it succeeded and nothing
// failed afterwards. A clean exit without confirmation is "unconfirmed".
func (j *flashJudge) confirmed() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.sawOK && !j.errAfterOK
}
