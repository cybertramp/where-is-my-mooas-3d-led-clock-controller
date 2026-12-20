package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRemote(t *testing.T) {
	var c controller
	if err := json.Unmarshal(signals, &c.commands); err != nil {
		t.Fatal(err)
	}
	if len(c.commands) != 11 {
		t.Fatal("expected 8 taps and 3 holds")
	}
	for name, payload := range c.commands {
		if !bytes.Contains(page, []byte(`data-command="`+name+`"`)) || !bytes.Contains(payload, []byte("ir_code_to_send")) {
			t.Fatal(name)
		}
	}
	h := c.handler()
	for _, tc := range []struct {
		method, path, body, origin string
		status                     int
	}{
		{"GET", "/", "", "", 200},
		{"GET", "/tests", "", "", 404},
		{"POST", "/command", `{"command":"unknown"}`, "", 400},
		{"POST", "/command", `{"command":"power"}`, "https://example.org", 403},
		{"POST", "/command", strings.Repeat("x", 1025), "", 400},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Errorf("%s %s got %d want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
}
