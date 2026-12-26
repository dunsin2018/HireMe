package emailnotify_test

import (
	"testing"

	"github.com/strelov1/freehire/internal/engage/emailnotify"
)

func TestFrom(t *testing.T) {
	for _, tc := range []struct {
		name, display, address, want string
	}{
		{"bare address gains a name", "HireMeToday", "team@hiremetoday.ca", `"HireMeToday" <team@hiremetoday.ca>`},
		{"existing name is replaced", "Ilya from HireMeToday", `HireMeToday <team@hiremetoday.ca>`, `"Ilya from HireMeToday" <team@hiremetoday.ca>`},
		{"no name leaves the address alone", "", "team@hiremetoday.ca", "team@hiremetoday.ca"},
		{"unparseable value passes through", "HireMeToday", "not-an-address", "not-an-address"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := emailnotify.From(tc.display, tc.address); got != tc.want {
				t.Errorf("From(%q, %q) = %q, want %q", tc.display, tc.address, got, tc.want)
			}
		})
	}
}
