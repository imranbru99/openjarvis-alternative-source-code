package app

import (
	"strings"
	"testing"
)

func TestParseFeed(t *testing.T) {
	for _, in := range []string{
		`<rss><channel><item><title>One [a]</title><link>https://x.co/1</link></item></channel></rss>`,
		`<feed xmlns="http://www.w3.org/2005/Atom"><entry><title>One [a]</title><link href="https://x.co/1"/></entry></feed>`,
	} {
		if got, err := parseFeed(strings.NewReader(in)); err != nil || got[0] != "- [One (a)](https://x.co/1)" {
			t.Errorf("%v %v", got, err)
		}
	}
}

func TestPlan(t *testing.T) {
	as := Row{"use_tasks": int64(1), "use_library": int64(1)}
	if p := plan("Remind me to call Rana by 2026-05-31", as); p[0].Tool != "add_task" || p[0].Args["title"] != "Call Rana" || p[0].Args["due"] != "2026-05-31" {
		t.Errorf("%+v", p)
	}
	if p := plan("Where is the toner?", as); p[0].Tool != "search_library" {
		t.Errorf("%+v", p)
	}
	if p := plan("Calculate 2+2", as); p != nil {
		t.Errorf("%+v", p)
	}
}

func TestSplitKeepsText(t *testing.T) {
	in := strings.Repeat("word ", 900) + "\n\nlast"
	if got := strings.Join(strings.Fields(strings.Join(split(in, 900), "")), ""); got != strings.Join(strings.Fields(in), "") {
		t.Error("text was lost")
	}
}
