//go:build browser

package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "github.com/onsi/gomega"

	"github.com/noonat/eyeball/internal/api"
	"github.com/noonat/eyeball/internal/store"
)

// phone sizes the page as the owner's phone does.
func (b *browser) phone(g *WithT) {
	g.THelper()
	b.call(g, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 390, "height": 800, "deviceScaleFactor": 2, "mobile": true,
	})
}

// longBody is a comment of many paragraphs, which makes its card much taller
// than the edit form that replaces it.
func longBody(n int) string {
	var parts []string
	for i := range n {
		parts = append(parts, fmt.Sprintf("Paragraph %d of a long comment that says something at length.", i+1))
	}
	return strings.Join(parts, "\n\n")
}

// A form the tap opened is brought into view once. A round fetched again,
// with the form open or after it closed, scrolls nothing and moves no focus.
func TestServer_Surface_browserEditBringsOnce(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	write(g, repo, "a.txt", "one\n")
	for i := range 6 {
		write(g, repo, fmt.Sprintf("d/%02d.txt", i), strings.Repeat("line\n", 40))
	}
	id := f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Paths: []string{"d"}, Note: "many"}).Review.ID
	round := f.latestRound(g, t, id)
	comment := f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelReview, Body: longBody(8)})
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `document.querySelectorAll("details.file .src").length > 100`)
	sel := fmt.Sprintf("#comment-%d", comment.ID)
	b.eval(g, fmt.Sprintf(`window.scrollTo(0, scrollY + document.querySelector("%s .acts a").getBoundingClientRect().top - 150), true`, sel))
	time.Sleep(300 * time.Millisecond)
	b.tap(g, sel+" .acts a")
	time.Sleep(500 * time.Millisecond)
	place := b.eval(g, `Math.round(scrollY)`)
	g.Expect(b.eval(g, `document.activeElement.tagName`)).To(Equal("TEXTAREA"))

	// The round is decided elsewhere and the stream says so. The open form holds
	// the fetch back, so nothing moves.
	f.decide(g, t, id, store.VerdictChanges, "")
	time.Sleep(1500 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(scrollY)`)).To(Equal(place), "a round fetched again scrolled the open form")
	g.Expect(b.eval(g, `document.activeElement.tagName`)).To(Equal("TEXTAREA"))

	// Cancel lets the held fetch through, and the form, closed, takes nothing
	// back with it.
	b.tap(g, sel+" .btn.ghost")
	b.waitFor(g, `document.querySelector(".page").dataset.acting === "late"`)
	time.Sleep(500 * time.Millisecond)
	place = b.eval(g, `Math.round(scrollY)`)
	b.eval(g, `document.activeElement.blur(), true`)
	time.Sleep(700 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(scrollY)`)).To(Equal(place), "a round fetched again scrolled after Cancel")
	g.Expect(b.eval(g, `document.activeElement.tagName`)).NotTo(Equal("TEXTAREA"))
	g.Expect(b.eval(g, `!!document.querySelector("`+sel+` textarea")`)).To(BeFalse())
}

// Tapping Edit on a comment keeps the comment on screen. The edit form is
// shorter than the card it replaces.
func TestServer_Surface_browserEditKeepsComment(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	write(g, repo, "a.txt", "one\n")
	for i := range 6 {
		write(g, repo, fmt.Sprintf("d/%02d.txt", i), strings.Repeat("line\n", 40))
	}
	id := f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Paths: []string{"d"}, Note: "many"}).Review.ID
	round := f.latestRound(g, t, id)
	early := f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelReview, Body: longBody(8)})
	late := f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelFile, Path: "d/05.txt", Body: longBody(8)})
	line := f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelLine, Path: "d/02.txt", StartLine: 3, EndLine: 3, Quoted: "line", Body: longBody(6)})
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector("#root details.file")`)
	b.waitFor(g, `document.querySelectorAll("details.file .src").length > 100`)

	cases := []struct {
		name    string
		comment store.Comment
		at      int // where the Edit link sits on screen before the tap
	}{
		{name: "review comment, link high on the screen", comment: early, at: 150},
		{name: "review comment, mid-screen", comment: early, at: 400},
		{name: "review comment, near the bottom", comment: early, at: 650},
		{
			name:    "file comment at the end of the page, mid-screen",
			comment: late,
			at:      400,
		},
		{
			name:    "file comment at the end of the page, near the bottom",
			comment: late,
			at:      650,
		},
		{name: "line comment, link high on the screen", comment: line, at: 150},
		{name: "line comment, mid-screen", comment: line, at: 400},
		{name: "line comment, near the bottom", comment: line, at: 650},
	}
	for _, c := range cases {
		sel := fmt.Sprintf("#comment-%d", c.comment.ID)
		measure := `(() => { const e = document.querySelector("` + sel + `"); const bar = document.querySelector("#bar"); const r = e.getBoundingClientRect(); return JSON.stringify({y: Math.round(scrollY), top: Math.round(r.top), bottom: Math.round(r.bottom), bar: Math.round(bar.getBoundingClientRect().height), docH: document.documentElement.scrollHeight}); })()`
		b.eval(g, fmt.Sprintf(`window.scrollTo(0, scrollY + document.querySelector("%s .acts a").getBoundingClientRect().top - %d), true`, sel, c.at))
		time.Sleep(300 * time.Millisecond)
		before := b.eval(g, measure)
		b.tap(g, sel+" .acts a")
		time.Sleep(500 * time.Millisecond)
		after := b.eval(g, measure)
		t.Logf("%s\n  before %v\n  after  %v", c.name, before, after)
		// The form is on screen, whole: its top at or below the header and its
		// bottom above the bar. The card it replaced was longer, and its Edit
		// link was at its foot, so a card whose head was already above the
		// screen left a form wholly above it.
		var got struct{ Top, Bottom, Bar int }
		g.Expect(json.Unmarshal([]byte(after.(string)), &got)).To(Succeed())
		g.Expect(got.Top).To(BeNumerically(">=", 51), c.name+": the form's top is under the header")
		g.Expect(got.Bottom).To(BeNumerically("<=", 800-got.Bar), c.name+": the form's bottom is under the bar")
		g.Expect(b.eval(g, `document.activeElement.tagName`)).To(Equal("TEXTAREA"), c.name+": the field has the focus")
		// Cancel puts the longer card back, and its top stays where the form's was.
		b.tap(g, sel+" .btn.ghost")
		time.Sleep(500 * time.Millisecond)
		back := b.eval(g, measure)
		g.Expect(json.Unmarshal([]byte(back.(string)), &got)).To(Succeed())
		g.Expect(got.Top).To(BeNumerically(">=", 51), c.name+": the card's top is under the header after Cancel")
		g.Expect(got.Top).To(BeNumerically("<", 800-got.Bar), c.name+": the card is below the bar after Cancel")
	}
}

// tap touches the middle of an element, as a finger does.
func (b *browser) tap(g *WithT, selector string) {
	g.THelper()
	b.call(g, "Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 1})
	at := b.eval(g, fmt.Sprintf(`(() => { const r = document.querySelector(%q).getBoundingClientRect(); return JSON.stringify([r.left + r.width / 2, r.top + r.height / 2]); })()`, selector))
	var xy [2]float64
	g.Expect(json.Unmarshal([]byte(at.(string)), &xy)).To(Succeed())
	point := []map[string]any{{"x": xy[0], "y": xy[1]}}
	b.call(g, "Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": point})
	b.call(g, "Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []map[string]any{}})
}
