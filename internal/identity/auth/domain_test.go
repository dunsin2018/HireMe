package auth

import "testing"

func TestCookieDomainForHost(t *testing.T) {
	domains := []string{"hiremetoday.ca", "example.ca"}
	cases := []struct {
		host string
		want string
	}{
		{"hiremetoday.ca", ".hiremetoday.ca"},       // apex
		{"apply.hiremetoday.ca", ".hiremetoday.ca"}, // subdomain shares
		{"example.ca", ".example.ca"},               // second domain
		{"agent.example.ca", ".example.ca"},         // its subdomain
		{"example.ca:8080", ".example.ca"},          // :port ignored
		{"localhost", ""},                           // dev -> host-only
		{"evil.com", ""},                            // unknown -> host-only
		{"nothiremetoday.ca", ""},                   // suffix must be dot-bounded
		{"hiremetoday.ca.evil.com", ""},             // not our domain
	}
	for _, tc := range cases {
		if got := CookieDomainForHost(tc.host, domains); got != tc.want {
			t.Errorf("CookieDomainForHost(%q) = %q, want %q", tc.host, got, tc.want)
		}
	}
}

// With no configured domains (dev) every host is host-only.
func TestCookieDomainForHost_NoDomains(t *testing.T) {
	if got := CookieDomainForHost("hiremetoday.ca", nil); got != "" {
		t.Errorf("got %q, want empty when no domains configured", got)
	}
}
