package main

import (
	"net"
	"net/http"
	"net/url"
)

// guard blocks requests that did not come from this app's own page: a web
// page on the internet must not be able to drive the local flasher (CSRF or
// DNS rebinding). Host and Origin must both be loopback.
func guard(next http.Handler) http.Handler {
	loop := func(hostport string) bool {
		h, _, err := net.SplitHostPort(hostport)
		if err != nil {
			h = hostport
		}
		return h == "127.0.0.1" || h == "localhost" || h == "[::1]" || h == "::1"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !loop(r.Host) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" {
			u, err := url.Parse(o)
			if err != nil || !loop(u.Host) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
