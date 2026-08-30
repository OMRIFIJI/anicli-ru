package common

import "testing"

func TestAppendHttp(t *testing.T) {
	tests := map[string]string{
		"//example.com/embed":       "https://example.com/embed",
		"https://example.com/embed": "https://example.com/embed",
		"http://example.com/embed":  "http://example.com/embed",
		"example.com/embed":         "https://example.com/embed",
	}
	for input, want := range tests {
		if got := AppendHttp(input); got != want {
			t.Errorf("AppendHttp(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestKodikAliases(t *testing.T) {
	origins := NewPlayerOriginMap()
	for _, domain := range []string{KodikDomain, LegacyKodikDomain} {
		if got := origins[domain]; got != Kodik {
			t.Errorf("origin for %q = %v, want Kodik", domain, got)
		}
	}
}
