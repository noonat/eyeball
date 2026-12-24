//go:build browser

package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "github.com/onsi/gomega"

	"github.com/noonat/eyeball/internal/api"
	"github.com/noonat/eyeball/internal/store"
)

// form, the bar must not stay hidden for a form that is no longer drawn.
func TestServer_Surface_browserBarReturnsWhenTheFormIsGone(t *testing.T) {
	cases := []string{"an empty composer", "an empty edit form"}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			f := newFixture(g, t)
			repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
			me := api.Caller{Dir: repo}
			write(g, repo, "b.txt", "gone\nsoon\n")
			id := f.request(g, t, api.RequestBody{Caller: me, Paths: []string{"a.txt", "b.txt"}, Note: "first"}).Review.ID
			round := f.latestRound(g, t, id)
			existing := f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelLine, Path: "a.txt", StartLine: 2, EndLine: 2, Quoted: "two", Body: "Why two?"})
			srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
			t.Cleanup(srv.Close)
			b := openBrowser(g, t)
			b.phone(g)
			b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
			b.waitFor(g, `!!document.querySelector("#root #bar")`)
			if name == "an empty composer" {
				b.eval(g, `document.querySelector("details.file[data-path='b.txt'] tr[data-line='1']").click(), true`)
				b.waitFor(g, `!!document.querySelector("tr.thread form.composer textarea")`)
			} else {
				b.eval(g, `document.querySelector("#comment-`+itoa(existing.ID)+` .acts a").click(), true`)
				b.waitFor(g, `!!document.querySelector("#comment-`+itoa(existing.ID)+` textarea")`)
				// The form holds the comment's own text, so it is emptied.
				b.typeInto(g, "#comment-"+itoa(existing.ID)+" textarea", "")
			}
			b.waitFor(g, `!document.querySelector("#bar")`)

			// The verdict goes out elsewhere, and the agent asks for a round in
			// which b.txt, the file the composer was on, is gone.
			f.decide(g, t, id, store.VerdictChanges, "")
			g.Expect(os.Remove(filepath.Join(repo, "b.txt"))).To(Succeed())
			f.request(g, t, api.RequestBody{Caller: me, Review: id, Note: "second"})
			b.waitFor(g, `document.querySelector(".page")?.dataset.acting === "open" && !!document.querySelector(".brief")`)
			time.Sleep(700 * time.Millisecond)
			g.Expect(b.eval(g, `!!document.querySelector("#bar")`)).To(BeTrue(), "the bar stayed hidden with no form on screen")
		})
	}
}

// text in it or not, and comes back when it closes by Cancel or by sending.
func TestServer_Surface_browserBarStepsAside(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	id := actingReview(g, t, f)
	existing := f.addComment(g, t, store.NewComment{RoundID: f.latestRound(g, t, id), Level: store.LevelReview, Body: "Existing."})
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector("#root #bar")`)
	bar := `!!document.querySelector("#bar")`
	steps := func(what string) {
		g.THelper()
		b.waitFor(g, `!document.querySelector("#bar")`)
		g.Expect(b.eval(g, bar)).To(BeFalse(), what)
	}
	returns := func(what string) {
		g.THelper()
		b.waitFor(g, bar)
		g.Expect(b.eval(g, bar)).To(BeTrue(), what)
	}

	// An anchored composer, empty: the bar is gone, and Cancel brings it back.
	b.eval(g, `document.querySelector("details.file tr[data-line='2']").click(), true`)
	b.waitFor(g, `!!document.querySelector("tr.thread form.composer textarea")`)
	steps("an empty composer left the bar")
	b.eval(g, `document.querySelector("tr.thread form.composer .btn.ghost").click(), true`)
	returns("Cancel did not bring the bar back")

	// The same composer, sent: the bar is back once the comment is stored.
	b.eval(g, `document.querySelector("details.file tr[data-line='2']").click(), true`)
	b.waitFor(g, `!!document.querySelector("tr.thread form.composer textarea")`)
	b.typeInto(g, "tr.thread form.composer textarea", "Why two?")
	steps("a composer with text left the bar")
	b.eval(g, `document.querySelector("tr.thread form.composer button[type=submit]").click(), true`)
	returns("sending did not bring the bar back")

	// An edit form, empty of changes: gone, and back on Cancel.
	b.eval(g, `document.querySelector("#comment-`+itoa(existing.ID)+` .acts a").click(), true`)
	steps("an edit form left the bar")
	b.eval(g, `document.querySelector("#comment-`+itoa(existing.ID)+` .btn.ghost").click(), true`)
	returns("Cancel on an edit did not bring the bar back")

	// An edit saved.
	b.eval(g, `document.querySelector("#comment-`+itoa(existing.ID)+` .acts a").click(), true`)
	steps("an edit form left the bar")
	b.typeInto(g, "#comment-"+itoa(existing.ID)+" textarea", "Edited.")
	b.eval(g, `document.querySelector("#comment-`+itoa(existing.ID)+` button[type=submit]").click(), true`)
	returns("saving did not bring the bar back")

	// Text in the review's own box, which is always open, and its sending.
	b.typeInto(g, ".page > form.composer textarea", "About the whole review.")
	steps("text in the review's box left the bar")
	b.eval(g, `document.querySelector(".page > form.composer button[type=submit]").click(), true`)
	returns("sending the review's box did not bring the bar back")
}

// and the keyboard then covers it unless the page scrolls it clear.
func TestServer_Surface_browserComposerClearsKeyboard(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	write(g, repo, "a.txt", "one\n")
	for i := range 6 {
		write(g, repo, fmt.Sprintf("d/%02d.txt", i), strings.Repeat("line\n", 40))
	}
	id := f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Paths: []string{"d"}, Note: "many"}).Review.ID
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `document.querySelectorAll("details.file .src").length > 100`)
	row := `document.querySelector("details.file[data-path='d/02.txt'] tr[data-line='20']")`
	b.eval(g, `window.scrollTo(0, scrollY + `+row+`.getBoundingClientRect().top - 700), true`)
	time.Sleep(300 * time.Millisecond)
	b.eval(g, row+`.click(), true`)
	b.waitFor(g, `!!document.querySelector("tr.thread form.composer textarea")`)
	time.Sleep(300 * time.Millisecond)
	form := `document.querySelector("tr.thread form.composer").getBoundingClientRect()`
	g.Expect(b.eval(g, `Math.round(`+form+`.bottom)`)).To(BeNumerically(">", 480), "the form was not at the foot of the screen to begin with")

	// The keyboard comes up: the screen above it is 464 high.
	b.call(g, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 390, "height": 464, "deviceScaleFactor": 2, "mobile": true,
	})
	time.Sleep(700 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(`+form+`.bottom)`)).To(BeNumerically("<=", 464), "the form is under the keyboard")
	g.Expect(b.eval(g, `Math.round(`+form+`.top)`)).To(BeNumerically(">=", 51), "the form is under the header")
}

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
		measure := `(() => { const e = document.querySelector("` + sel + `"); const r = e.getBoundingClientRect(); return JSON.stringify({y: Math.round(scrollY), top: Math.round(r.top), bottom: Math.round(r.bottom), docH: document.documentElement.scrollHeight}); })()`
		b.eval(g, fmt.Sprintf(`window.scrollTo(0, scrollY + document.querySelector("%s .acts a").getBoundingClientRect().top - %d), true`, sel, c.at))
		time.Sleep(300 * time.Millisecond)
		before := b.eval(g, measure)
		b.tap(g, sel+" .acts a")
		time.Sleep(500 * time.Millisecond)
		after := b.eval(g, measure)
		t.Logf("%s\n  before %v\n  after  %v", c.name, before, after)
		// The form is on screen, whole: its top at or below the header and its
		// bottom on the screen. The card it replaced was longer, and its Edit
		// link was at its foot, so a card whose head was already above the
		// screen left a form wholly above it.
		var got struct{ Top, Bottom int }
		g.Expect(json.Unmarshal([]byte(after.(string)), &got)).To(Succeed())
		g.Expect(got.Top).To(BeNumerically(">=", 51), c.name+": the form's top is under the header")
		g.Expect(got.Bottom).To(BeNumerically("<=", 800), c.name+": the form's bottom is below the screen")
		g.Expect(b.eval(g, `!!document.querySelector("#bar")`)).To(BeFalse(), c.name+": the bar is drawn beside the form")
		g.Expect(b.eval(g, `document.activeElement.tagName`)).To(Equal("TEXTAREA"), c.name+": the field has the focus")
		// Cancel puts the longer card back, and its top stays where the form's was.
		b.tap(g, sel+" .btn.ghost")
		time.Sleep(500 * time.Millisecond)
		back := b.eval(g, measure)
		g.Expect(json.Unmarshal([]byte(back.(string)), &got)).To(Succeed())
		g.Expect(got.Top).To(BeNumerically(">=", 51), c.name+": the card's top is under the header after Cancel")
		g.Expect(got.Top).To(BeNumerically("<", 800), c.name+": the card is below the screen after Cancel")
		g.Expect(b.eval(g, `!!document.querySelector("#bar")`)).To(BeTrue(), c.name+": the bar did not come back after Cancel")
	}
}

// app holds, not in the view alone.
func TestServer_Surface_browserEditSurvivesATakeUpInAFetchedCard(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	write(g, repo, "a.txt", "one\n")
	for i := range 12 {
		write(g, repo, fmt.Sprintf("d/%02d.txt", i), strings.Repeat("line\n", 40))
	}
	id := f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Paths: []string{"d"}, Note: "many"}).Review.ID
	round := f.latestRound(g, t, id)
	c := f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelFile, Path: "d/05.txt", Body: "Keep the old name."})
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector("#root details.file")`)
	sel := fmt.Sprintf("#comment-%d", c.ID)
	b.eval(g, `document.querySelector("details.file[data-path='d/05.txt']").scrollIntoView(), true`)
	b.waitFor(g, `!!document.querySelector("`+sel+` .acts a")`)
	b.eval(g, `document.querySelector("`+sel+` .acts a").click(), true`)
	b.waitFor(g, `!!document.querySelector("`+sel+` textarea")`)
	b.typeInto(g, sel+" textarea", "")

	// A verdict elsewhere makes a newer view of the same round. The empty form
	// does not hold it back, and its comment is still there to edit.
	f.decide(g, t, id, store.VerdictChanges, "")
	b.waitFor(g, `document.querySelector(".page").dataset.acting === "late"`)
	time.Sleep(500 * time.Millisecond)
	g.Expect(b.eval(g, `!!document.querySelector("`+sel+` textarea")`)).To(BeTrue(), "the edit form of a comment in a fetched card was closed")
}

// stored, so the bar does not bring it back when it returns.
func TestServer_Surface_browserRefusalGoesWithAComment(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	id := actingReview(g, t, f)
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector("#root #bar")`)
	b.eval(g, `document.querySelector("#bar button[value=changes]").click(), true`)
	b.waitFor(g, `!!document.querySelector("#bar .notice.warn")`)

	b.typeInto(g, ".page > form.composer textarea", "Say what the control is.")
	b.waitFor(g, `!document.querySelector("#bar")`)
	b.eval(g, `document.querySelector(".page > form.composer button[type=submit]").click(), true`)
	b.waitFor(g, `!!document.querySelector("#bar")`)
	b.waitFor(g, `document.querySelectorAll("#comments-review .comment:not([data-sending])").length === 1`)
	time.Sleep(300 * time.Millisecond)
	g.Expect(b.eval(g, `!!document.querySelector("#bar .notice.warn")`)).To(BeFalse(), "the refusal came back with the bar")
}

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

// The decision bar steps aside while a composer or an edit form is open, with
// A newer round arrives while an empty composer or an empty edit form is open.
// Neither holds the round back, so it is taken up. If it has no place for the
// A composer opened low on the screen ends above the keyboard. Headless
// Chromium has no keyboard, so the visual viewport is shrunk to what a phone
// leaves above one after the field has the focus, which is what iOS does when
// the keyboard comes up: the form is scrolled to the foot of the screen first,
// A form the tap opened is brought into view once. A round fetched again,
// Tapping Edit on a comment keeps the comment on screen. The edit form is
// An emptied edit form on a comment in a card whose body was fetched later
// survives a newer view of the same round: the comment is in the card body the
// A refusal of a change request with no comment is gone once a comment is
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
