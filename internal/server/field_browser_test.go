//go:build browser

package server

import (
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

// screenHeight sets the visible height of the phone, which is what the
// keyboard shrinks.
func (b *browser) screenHeight(g *WithT, height int) {
	g.THelper()
	b.call(g, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 390, "height": height, "deviceScaleFactor": 2, "mobile": true,
	})
}

// screenSize sets the width and the visible height of the phone, as turning it
// does.
func (b *browser) screenSize(g *WithT, width, height int) {
	g.THelper()
	b.call(g, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": width, "height": height, "deviceScaleFactor": 2, "mobile": true,
	})
}

// lines is n short lines, which is n rows of a field.
func lines(n int) string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf("Line %d of the comment.", i+1))
	}
	return strings.Join(out, "\n")
}

// fieldReview opens a review of six files of forty lines, so a row can sit low
// on the screen, with a comment of twelve lines in the review's list and one
// at the foot of the last file.
func fieldReview(g *WithT, t *testing.T, f *fixture) (id int64, top, foot store.Comment) {
	g.THelper()
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	write(g, repo, "a.txt", "one\n")
	for i := range 6 {
		write(g, repo, fmt.Sprintf("d/%02d.txt", i), strings.Repeat("line\n", 40))
	}
	id = f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Paths: []string{"d"}, Note: "many"}).Review.ID
	round := f.latestRound(g, t, id)
	top = f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelReview, Body: lines(12)})
	foot = f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelFile, Path: "d/05.txt", Body: lines(12)})
	return id, top, foot
}

// openComposerLow opens a composer on a row at the foot of an 800 pixel screen
// and returns the browser, with the keyboard still down.
func openComposerLow(g *WithT, t *testing.T) *browser {
	g.THelper()
	f := newFixture(g, t)
	id, _, _ := fieldReview(g, t, f)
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
	return b
}

const composerForm = `document.querySelector("tr.thread form.composer")`
const composerArea = "tr.thread form.composer textarea"

// Edit on a comment of twelve lines opens a form that is already grown when
// the first scroll runs, ends above the keyboard, and keeps its place as text
// is typed and deleted at the foot of the page.
func TestServer_Surface_browserEditFormGrows(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	id, top, foot := fieldReview(g, t, f)
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `document.querySelectorAll("details.file .src").length > 100`)
	b.screenHeight(g, 464)
	time.Sleep(500 * time.Millisecond)

	sel := fmt.Sprintf("#comment-%d", top.ID)
	area := `document.querySelector("` + sel + ` textarea")`
	b.eval(g, fmt.Sprintf(`window.scrollTo(0, scrollY + document.querySelector("%s .acts a").getBoundingClientRect().top - 320), true`, sel))
	time.Sleep(300 * time.Millisecond)
	// The textarea's height at the moment bringIntoView asks for its scroll,
	// which is inside a layout effect of the edit form. A field sized in a
	// passive effect, or only on the first input, reads 66 here. A scroll
	// listener would not tell the two apart, since React runs a passive effect
	// from a tap before the scroll event is dispatched.
	b.eval(g, `window.__heights = []; const original = Element.prototype.scrollIntoView; Element.prototype.scrollIntoView = function (...args) { const a = `+area+`; if (a) window.__heights.push(Math.round(a.getBoundingClientRect().height)); return original.apply(this, args); }, true`)
	b.tap(g, sel+" .acts a")
	b.waitFor(g, `!!`+area)
	time.Sleep(800 * time.Millisecond)
	first := b.eval(g, `window.__heights.length ? window.__heights[0] : 0`)
	g.Expect(first).To(BeNumerically(">", 150), "the form was not grown when bringIntoView scrolled to it")
	form := `document.querySelector("` + sel + `").getBoundingClientRect()`
	g.Expect(b.eval(g, `Math.round(`+form+`.bottom)`)).To(BeNumerically("<=", 464))
	g.Expect(b.eval(g, `Math.round(`+form+`.top)`)).To(BeNumerically(">=", 51))
	b.eval(g, `document.querySelector("`+sel+` .btn.ghost").click(), true`)

	// At the foot of the page the field is measured at its automatic height,
	// which shortens the page and clamps the scroll position. Typing past the
	// cap leaves the position where it was, and deleting the text shrinks the
	// field.
	b.screenHeight(g, 800)
	// Chromium's scroll anchoring puts the position back after the measure on
	// its own, and WebKit has none, so it is turned off here to test the code
	// that restores the position for the phone.
	b.eval(g, `document.documentElement.style.overflowAnchor = "none", true`)
	time.Sleep(300 * time.Millisecond)
	fsel := fmt.Sprintf("#comment-%d", foot.ID)
	farea := `document.querySelector("` + fsel + ` textarea")`
	b.eval(g, `document.querySelector("`+fsel+` .acts a").click(), true`)
	b.waitFor(g, `!!`+farea)
	b.eval(g, farea+`.focus({preventScroll: true}), true`)
	b.typeInto(g, fsel+" textarea", lines(30))
	time.Sleep(300 * time.Millisecond)
	b.eval(g, `window.scrollTo(0, document.documentElement.scrollHeight), true`)
	time.Sleep(300 * time.Millisecond)
	place := b.eval(g, `Math.round(scrollY)`)
	b.typeInto(g, fsel+" textarea", lines(31))
	time.Sleep(300 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(scrollY)`)).To(Equal(place), "typing at the foot moved the page")

	b.typeInto(g, fsel+" textarea", "")
	time.Sleep(300 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(`+farea+`.getBoundingClientRect().height)`)).To(BeNumerically("<=", 70), "the field did not shrink")
	g.Expect(b.eval(g, `Math.round(scrollY) <= Math.round(document.documentElement.scrollHeight - innerHeight)`)).To(BeTrue())
}

// A field grown with the keyboard down shrinks to the cap when the keyboard
// comes up, and grows again when it goes, since the cap is half of the visual
// viewport and the field reads it again on each resize.
func TestServer_Surface_browserFieldFollowsKeyboard(t *testing.T) {
	g := NewWithT(t)
	b := openComposerLow(g, t)
	area := `document.querySelector("` + composerArea + `")`
	b.typeInto(g, composerArea, lines(30))
	time.Sleep(300 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(`+area+`.getBoundingClientRect().height)`)).To(BeNumerically("~", 400, 1), "half of 800")

	b.screenHeight(g, 464)
	time.Sleep(700 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(`+area+`.getBoundingClientRect().height)`)).To(BeNumerically("~", 232, 1), "the field kept its height as the keyboard came up")

	b.screenHeight(g, 800)
	time.Sleep(700 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(`+area+`.getBoundingClientRect().height)`)).To(BeNumerically("~", 400, 1), "the field stayed small as the keyboard went")
}

// A composer low on the screen, with the keyboard up, stays above the keyboard
// and under the header as the reader types, after the fit that opened it has
// stopped listening. Each line grows the field, and the growth is what scrolls
// the form clear again.
func TestServer_Surface_browserFieldGrowsAboveKeyboard(t *testing.T) {
	g := NewWithT(t)
	b := openComposerLow(g, t)
	b.screenHeight(g, 464)
	// keepAboveKeyboard stops itself after two seconds, so only the growth's own
	// fit can move the form from here.
	time.Sleep(2500 * time.Millisecond)
	b.eval(g, `document.querySelector("`+composerArea+`").focus({preventScroll: true}), true`)
	g.Expect(b.eval(g, `document.activeElement === document.querySelector("`+composerArea+`")`)).To(BeTrue())
	for n := 1; n <= 8; n++ {
		b.typeInto(g, composerArea, lines(n))
		time.Sleep(50 * time.Millisecond)
	}
	b.eval(g, `document.dispatchEvent(new KeyboardEvent("keydown", {key: "a", bubbles: true})), true`)
	time.Sleep(300 * time.Millisecond)
	height := b.eval(g, `document.querySelector("`+composerArea+`").getBoundingClientRect().height`)
	g.Expect(height).To(BeNumerically(">", 64), "the field did not grow")
	g.Expect(height).To(BeNumerically("<=", 232))
	g.Expect(b.eval(g, `Math.round(`+composerForm+`.getBoundingClientRect().bottom)`)).To(BeNumerically("<=", 464), "the form's foot is under the keyboard")
	g.Expect(b.eval(g, `Math.round(`+composerForm+`.getBoundingClientRect().top)`)).To(BeNumerically(">=", 51), "the form is under the header")

	// Thirty lines stop at the cap and scroll inside.
	b.typeInto(g, composerArea, lines(30))
	time.Sleep(300 * time.Millisecond)
	area := `document.querySelector("` + composerArea + `")`
	g.Expect(b.eval(g, `Math.round(`+area+`.getBoundingClientRect().height)`)).To(BeNumerically("~", 232, 1))
	g.Expect(b.eval(g, area+`.scrollHeight > `+area+`.clientHeight`)).To(BeTrue(), "the field does not scroll inside")
	g.Expect(b.eval(g, `Math.round(`+composerForm+`.getBoundingClientRect().bottom)`)).To(BeNumerically("<=", 464))
	g.Expect(b.eval(g, `Math.round(`+composerForm+`.getBoundingClientRect().top)`)).To(BeNumerically(">=", 51))
}

// The review's own box takes the same text, grows, and stays above the
// keyboard.
func TestServer_Surface_browserReviewBoxGrows(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	id, _, _ := fieldReview(g, t, f)
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector(".page > form.composer textarea")`)
	b.screenHeight(g, 464)
	time.Sleep(500 * time.Millisecond)
	sel := ".page > form.composer textarea"
	b.eval(g, `document.querySelector("`+sel+`").focus({preventScroll: true}), true`)
	counts := []int{4, 8, 12}
	for _, n := range counts {
		b.typeInto(g, sel, lines(n))
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(document.querySelector("`+sel+`").getBoundingClientRect().height)`)).To(BeNumerically(">", 150))
	form := `document.querySelector(".page > form.composer").getBoundingClientRect()`
	g.Expect(b.eval(g, `Math.round(`+form+`.bottom)`)).To(BeNumerically("<=", 464), "the box's foot is under the keyboard")
	g.Expect(b.eval(g, `Math.round(`+form+`.top)`)).To(BeNumerically(">=", 51))
}

// A phone turned from landscape to portrait rewraps the text of a field that is
// below its cap and has no focus. Its old height would hide the new lines, with
// overflow hidden so they cannot be scrolled to, so a width that changed sizes
// it again.
func TestServer_Surface_browserUnfocusedFieldFollowsRotation(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	id, _, _ := fieldReview(g, t, f)
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.call(g, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 800, "height": 390, "deviceScaleFactor": 2, "mobile": true,
	})
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector(".page > form.composer textarea")`)
	box := ".page > form.composer textarea"
	long := strings.Repeat("Words that run on past the end of the line. ", 4)
	b.typeInto(g, box, long+"\n"+long+"\n"+long)
	time.Sleep(300 * time.Millisecond)
	area := `document.querySelector("` + box + `")`
	g.Expect(b.eval(g, area+`.scrollHeight <= `+area+`.clientHeight`)).To(BeTrue(), "the box does not hold its text in landscape")

	b.screenSize(g, 390, 800)
	time.Sleep(700 * time.Millisecond)
	g.Expect(b.eval(g, `document.activeElement === `+area)).To(BeFalse())
	g.Expect(b.eval(g, area+`.scrollHeight <= `+area+`.clientHeight`)).To(BeTrue(), "the rewrapped text is hidden by the old height")
}

// A field the reader is not typing in keeps its height when the keyboard comes
// up. The review's box sits above every file and holds a saved draft, so
// re-capping it on a visual viewport resize would move every row below it.
func TestServer_Surface_browserUnfocusedFieldKeepsHeight(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	id, _, _ := fieldReview(g, t, f)
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `document.querySelectorAll("details.file .src").length > 100`)
	box := ".page > form.composer textarea"
	b.typeInto(g, box, lines(12))
	time.Sleep(300 * time.Millisecond)
	g.Expect(b.eval(g, `document.activeElement === document.querySelector("`+box+`")`)).To(BeFalse(), "the box has the focus")
	g.Expect(b.eval(g, `Math.round(document.querySelector("`+box+`").getBoundingClientRect().height)`)).To(BeNumerically(">", 232), "the box is not taller than the cap it will meet")

	row := `document.querySelector("details.file[data-path='d/02.txt'] tr[data-line='20']")`
	b.eval(g, `window.scrollTo(0, scrollY + `+row+`.getBoundingClientRect().top - 400), true`)
	time.Sleep(300 * time.Millisecond)
	before := b.eval(g, `Math.round(`+row+`.getBoundingClientRect().top)`)
	b.screenHeight(g, 464)
	time.Sleep(700 * time.Millisecond)
	g.Expect(b.eval(g, `Math.round(`+row+`.getBoundingClientRect().top)`)).To(Equal(before), "the box was sized again and moved the rows below it")

	// It is sized for the keyboard once it has the focus.
	// A focus from a script raises no event in a page that does not have the
	// focus, so the page is made to believe it has.
	b.call(g, "Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true})
	b.eval(g, `document.querySelector("`+box+`").focus({preventScroll: true}), true`)
	time.Sleep(300 * time.Millisecond)
	g.Expect(b.eval(g, `document.activeElement === document.querySelector("`+box+`")`)).To(BeTrue())
	g.Expect(b.eval(g, `Math.round(document.querySelector("`+box+`").getBoundingClientRect().height)`)).To(BeNumerically("~", 232, 1), "the box kept its height with the focus")
}
