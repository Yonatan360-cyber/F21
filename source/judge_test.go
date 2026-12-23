package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func judge(werr error, lines ...string) bool {
	j := &flashJudge{}
	for _, l := range lines {
		j.observe(l)
	}
	return j.ok(werr)
}

func TestJudgeFlash(t *testing.T) {
	if !judge(nil, "Connecting...", "ErrorCode: 0", "Download Succeeded") {
		t.Error("ErrorCode: 0 must not count as an error")
	}
	if !judge(nil, "no error", "All command exec done!") {
		t.Error("'no error' must not fail")
	}
	if judge(errors.New("exit 1"), "Download Succeeded") {
		t.Error("non-zero exit must fail")
	}
	if judge(nil, "Download Succeeded", "ERROR: STATUS_BROM_CMD_FAIL") {
		t.Error("error after success must fail")
	}
	if !judge(nil, "ERROR: usb timeout, retrying", "Download Succeeded") {
		t.Error("error before final success is a retry, should pass")
	}
	if judge(nil, "ERROR: DA download failed") {
		t.Error("error without success must fail")
	}
}

func TestHostGuard(t *testing.T) {
	h := guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	cases := []struct {
		host, origin string
		want         int
	}{
		{"127.0.0.1:5000", "", 200},
		{"127.0.0.1:5000", "http://127.0.0.1:5000", 200},
		{"evil.com:5000", "", 403},
		{"127.0.0.1:5000", "http://evil.com", 403},
	}
	for _, c := range cases {
		r := httptest.NewRequest("POST", "/api/flash", nil)
		r.Host = c.host
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("host=%q origin=%q got %d want %d", c.host, c.origin, w.Code, c.want)
		}
	}
}

func TestJudgeConfirmed(t *testing.T) {
	j := &flashJudge{}
	j.observe("Connecting...")
	if j.confirmed() {
		t.Error("no success marker yet")
	}
	j.observe("Download Succeeded")
	if !j.confirmed() {
		t.Error("success marker should confirm")
	}
	j.observe("ERROR: STATUS_BROM_CMD_FAIL")
	if j.confirmed() {
		t.Error("error after success must unconfirm")
	}
}
