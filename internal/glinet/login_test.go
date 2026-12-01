package glinet

import (
	"encoding/json"
	"testing"
)

func TestNormalizeBaseURL(t *testing.T) {
	cases := map[string]string{
		"192.168.8.1":                  "http://192.168.8.1",
		"http://192.168.8.1/#/clients": "http://192.168.8.1",
		"https://router.lan:443/":      "https://router.lan",
		"http://192.168.8.1:8080/cgi":  "http://192.168.8.1:8080",
		"":                             "",
	}
	for in, want := range cases {
		if got := NormalizeBaseURL(in); got != want {
			t.Errorf("NormalizeBaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLogRPCPreservesLiteralControlsAndEscapes(t *testing.T) {
	raw := []byte("{\n  \"result\": {\"log\": \"first\nsecond\t\x1b[31m \\\"msg\\\" \\\\path\\nnext\"}}")
	var reply struct {
		Result struct{ Log string }
	}
	if err := json.Unmarshal(escapeLogControls(raw), &reply); err != nil {
		t.Fatal(err)
	}
	if reply.Result.Log != "first\nsecond\t\x1b[31m \"msg\" \\path\nnext" {
		t.Fatalf("%q", reply.Result.Log)
	}
}
