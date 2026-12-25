package app

import (
	"strings"
	"testing"
)

// Some letters change their length when they are lower-cased. That must not move a cut.
func TestLettersThatChangeLength(t *testing.T) {
	for _, l := range []string{"İ", "Ⱥ", "K"} {
		name := "Zoe" + strings.Repeat(l, 14)
		p := plan("Remind me to "+name+" by 2026-05-31", Row{"use_tasks": int64(1)})
		if len(p) == 0 || p[0].Args["title"] != name || p[0].Args["due"] != "2026-05-31" {
			t.Errorf("%q: %+v", l, p)
		}
	}
}
