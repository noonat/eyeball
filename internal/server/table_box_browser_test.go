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

// wideTableReview is a review of a document with a table of six columns of long
// cells, at the phone's width, under the surface's own policy and with the
// app's fonts loaded. Row 6 of twelve changed, so the rows around it show and
// the rest fold, and row 8 has a comment under it. A row i is on line 4+i.
func wideTableReview(g *WithT, t *testing.T, f *fixture) *browser {
	g.THelper()
	repo := gitRepo(g, filepath.Join(t.TempDir(), "notes"))
	write(g, repo, "a.txt", "one\n")
	var before, after strings.Builder
	head := "# Stock\n\n| Part | Supplier | Description | Notes | Qty | Location |\n|---|---|---|---|---|---|\n"
	before.WriteString(head)
	after.WriteString(head)
	for i := 1; i <= 12; i++ {
		now := i * 10
		if i == 6 {
			now = 55
		}
		row := "| Part %d-A | Supplier number %d and sons | A longer description of the part, row %d, for the stories | Notes on delivery and storage for row %d of the table | %d | Shelf %d, the back room |\n"
		fmt.Fprintf(&before, row, i, i, i, i, i*10, i)
		fmt.Fprintf(&after, row, i, i, i, i, now, i)
	}
	commitFile(g, repo, "stock.md", before.String())
	write(g, repo, "stock.md", after.String())
	id := f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Paths: []string{"stock.md"}, Note: "stock"}).Review.ID
	f.addComment(g, t, store.NewComment{
		RoundID:   f.latestRound(g, t, id),
		Level:     store.LevelPassage,
		Path:      "stock.md",
		StartLine: 12,
		EndLine:   12,
		Quoted:    "| Part 8-A |",
		Body:      "Is this the count after the delivery?",
	})
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.call(g, "Page.enable", map[string]any{})
	b.call(g, "Page.addScriptToEvaluateOnNewDocument", map[string]any{
		"source": `window.__blocked = []; addEventListener("securitypolicyviolation", (e) => window.__blocked.push(e.violatedDirective + " " + e.blockedURI));`,
	})
	b.call(g, "Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 800, "deviceScaleFactor": 2, "mobile": true})
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector("#root .tablebox .comment")`)
	b.waitFor(g, `document.fonts.ready.then(() => [...document.fonts].some((f) => f.family.includes("Literata") && f.status === "loaded"))`)
	return b
}

const tableBox = `document.querySelector(".tablebox")`

// atBoxEdge asserts that an element starts at the box's left edge and is as wide
// as the box's visible width, which is where a sticky card stays while the cells
// scroll, and that it does not run past the box's right edge.
func atBoxEdge(g *WithT, b *browser, element, where string) {
	g.THelper()
	g.Expect(b.eval(g, `Math.round(`+element+`.getBoundingClientRect().left - `+tableBox+`.getBoundingClientRect().left)`)).To(BeEquivalentTo(0), "the form is not at the box's left edge, "+where)
	g.Expect(b.eval(g, `Math.round(`+element+`.getBoundingClientRect().width)`)).To(Equal(b.eval(g, tableBox+`.clientWidth`)), "the form is not as wide as the box, "+where)
}

// tableCh is the width of a "0" in a cell's font, which is what 1ch is there.
const tableCh = `(() => { const c = document.querySelector(".tablebox td"); const s = document.createElement("span"); s.style.cssText = "position:absolute;visibility:hidden;white-space:nowrap;font:" + getComputedStyle(c).font; s.textContent = "0".repeat(100); c.append(s); const w = s.getBoundingClientRect().width / 100; s.remove(); return w; })()`

// A tap on a row of a scrolled box opens a composer under that row, inside the
// box, and the field stays above the keyboard as it grows, as it does under a
// line of code.
func TestServer_Surface_browserTableBoxComposer(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	b := wideTableReview(g, t, f)
	b.eval(g, tableBox+`.scrollLeft = 400, true`)
	time.Sleep(300 * time.Millisecond)
	row := `document.querySelector(".tablebox .blk.changed")`
	b.eval(g, row+`.scrollIntoView({block: "center"}), true`)
	time.Sleep(300 * time.Millisecond)
	// A tap lands on a cell, which is under the finger where the box has
	// scrolled to.
	b.eval(g, `(() => { const c = [...`+row+`.querySelectorAll("td")][2]; const r = c.getBoundingClientRect(); c.dispatchEvent(new MouseEvent("click", {bubbles: true, clientX: r.left + 5, clientY: r.top + 5})); })()`)
	b.waitFor(g, `!!`+row+`.nextElementSibling?.querySelector("form.composer textarea")`)
	// The keyboard takes the bottom of a phone as the composer opens, inside the
	// two seconds its fit listens for it.
	b.screenHeight(g, 464)
	g.Expect(b.eval(g, `Math.round(`+tableBox+`.scrollLeft)`)).To(BeEquivalentTo(400), "the tap reset the box's scroll")
	form := row + `.nextElementSibling.querySelector("form.composer")`
	g.Expect(b.eval(g, tableBox+`.contains(`+form+`)`)).To(BeTrue(), "the composer is in the box")
	atBoxEdge(g, b, form, "scrolled to 400")

	// keepAboveKeyboard stops itself after two seconds, so only the growth's own
	// fit can move the form from here.
	time.Sleep(2500 * time.Millisecond)
	area := `.tablebox form.composer textarea`
	b.eval(g, `document.querySelector("`+area+`").focus({preventScroll: true}), true`)
	g.Expect(b.eval(g, `document.activeElement === document.querySelector("`+area+`")`)).To(BeTrue())
	for n := 1; n <= 8; n++ {
		b.typeInto(g, area, lines(n))
		time.Sleep(50 * time.Millisecond)
	}
	b.eval(g, `document.dispatchEvent(new KeyboardEvent("keydown", {key: "a", bubbles: true})), true`)
	time.Sleep(300 * time.Millisecond)
	g.Expect(b.eval(g, `document.querySelector("`+area+`").getBoundingClientRect().height`)).To(BeNumerically(">", 64), "the field did not grow")
	g.Expect(b.eval(g, `Math.round(`+form+`.getBoundingClientRect().bottom)`)).To(BeNumerically("<=", 464), "the form's foot is under the keyboard")
	g.Expect(b.eval(g, `Math.round(`+form+`.getBoundingClientRect().top)`)).To(BeNumerically(">=", 51), "the form is under the header")
}

// A tap on a row inside an opened fold of a scrolled box opens a composer that
// stays at the box's left edge as well: what follows a row in a fold is a child
// of the details element, not of the box, and a rule written for the box's own
// children missed it.
func TestServer_Surface_browserTableBoxFoldComposer(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	b := wideTableReview(g, t, f)
	b.eval(g, `document.querySelector(".tablebox details.fold > summary").click(), true`)
	b.waitFor(g, `document.querySelector(".tablebox details.fold").open === true`)
	b.eval(g, tableBox+`.scrollLeft = 400, true`)
	row := `document.querySelector(".tablebox details.fold .blk:nth-of-type(2)")`
	b.eval(g, row+`.scrollIntoView({block: "center"}), true`)
	time.Sleep(300 * time.Millisecond)
	b.eval(g, `(() => { const c = `+row+`.querySelector("td"); const r = c.getBoundingClientRect(); c.dispatchEvent(new MouseEvent("click", {bubbles: true, clientX: r.left + 5, clientY: r.top + 5})); })()`)
	b.waitFor(g, `!!`+row+`.nextElementSibling?.querySelector("form.composer textarea")`)
	form := row + `.nextElementSibling.querySelector("form.composer")`
	g.Expect(b.eval(g, `!!`+form+`.closest("details.fold")`)).To(BeTrue(), "the composer is in the fold")
	g.Expect(b.eval(g, `Math.round(`+tableBox+`.scrollLeft)`)).To(BeEquivalentTo(400), "the tap reset the box's scroll")
	atBoxEdge(g, b, form, "in a fold, scrolled to 400")
	b.eval(g, tableBox+`.scrollLeft = 0, true`)
	time.Sleep(300 * time.Millisecond)
	atBoxEdge(g, b, form, "in a fold, scrolled back to 0")
}

// A table of six long columns scrolls sideways inside its box and the page does
// not. The box takes its width from properties the app sets through the CSSOM,
// which the surface's policy does not govern, and no cell is left under four
// characters of content in the app's own font. Scrolled, the columns of every
// row still match, a comment card stays at the box's left edge, and the change
// rule is drawn beside the changed row alone.
func TestServer_Surface_browserTableBoxScrolls(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	b := wideTableReview(g, t, f)

	g.Expect(b.eval(g, `window.__blocked.join("; ")`)).To(BeEmpty(), "the policy blocked something")
	g.Expect(b.eval(g, `document.querySelectorAll(".tablebox").length`)).To(BeEquivalentTo(1), "one box for the table")
	chars := b.eval(g, `parseFloat(`+tableBox+`.style.getPropertyValue("--table-chars"))`)
	g.Expect(chars).To(BeNumerically(">", 100), "the box's custom property is not set")
	ch := b.eval(g, tableCh).(float64)
	visible, scrollable := b.eval(g, tableBox+`.clientWidth`), b.eval(g, tableBox+`.scrollWidth`)
	t.Logf("1ch at --t-sm with the app's font: %.3f px; --table-chars %v; box %v of %v px", ch, chars, visible, scrollable)
	g.Expect(b.eval(g, tableBox+`.scrollWidth`)).To(BeNumerically("~", chars.(float64)*ch+17, 2), "the box is not as wide as its weights ask")
	g.Expect(b.eval(g, tableBox+`.scrollWidth > `+tableBox+`.clientWidth`)).To(BeTrue(), "the box does not scroll")
	g.Expect(b.eval(g, `document.documentElement.scrollWidth`)).To(BeEquivalentTo(390), "the page scrolls sideways")

	// The narrowest content width of any shown cell, in characters.
	least := `Math.min(...[...document.querySelectorAll(".tablebox .blk td, .tablebox .blk th")].filter((c) => !c.closest("del") && !c.closest("details.fold:not([open])")).map((c) => { const s = getComputedStyle(c); return (c.getBoundingClientRect().width - parseFloat(s.paddingLeft) - parseFloat(s.paddingRight) - parseFloat(s.borderLeftWidth) / 2 - parseFloat(s.borderRightWidth) / 2) / ` + tableCh + `; }))`
	g.Expect(b.eval(g, least)).To(BeNumerically(">=", 4), "a column is squeezed under four characters")

	edges := `[...document.querySelectorAll(".tablebox .blk table")].filter((t) => !t.closest("del") && !t.closest("details.fold:not([open])")).map((t) => { const l = t.getBoundingClientRect().left; return [...t.querySelectorAll("th, td")].map((c) => Math.round(c.getBoundingClientRect().left - l)).join(","); })`
	g.Expect(b.eval(g, `new Set(`+edges+`).size`)).To(BeEquivalentTo(1), "the columns do not line up")

	card := `document.querySelector(".tablebox #thread-12, .tablebox [id^='thread-']")`
	rule := func(blk string) string {
		return `(() => { const s = getComputedStyle(` + blk + `, "::before"); return [s.content, s.width, s.backgroundColor].join("|"); })()`
	}
	changed := `document.querySelector(".tablebox .blk.changed")`
	kept := `document.querySelector(".tablebox .blk:not(.changed)")`
	vivid := b.eval(g, `(() => { const p = document.createElement("div"); p.style.backgroundColor = "var(--add-vivid)"; document.body.append(p); const c = getComputedStyle(p).backgroundColor; p.remove(); return c; })()`)
	scrolls := []int{0, 400}
	for _, left := range scrolls {
		b.eval(g, fmt.Sprintf(`%s.scrollLeft = %d, true`, tableBox, left))
		time.Sleep(300 * time.Millisecond)
		b.eval(g, changed+`.scrollIntoView({block: "center"}), true`)
		time.Sleep(300 * time.Millisecond)
		where := fmt.Sprintf("at scrollLeft %d", left)
		g.Expect(b.eval(g, `Math.round(`+tableBox+`.scrollLeft)`)).To(BeEquivalentTo(left))
		g.Expect(b.eval(g, `new Set(`+edges+`).size`)).To(BeEquivalentTo(1), "the columns do not line up "+where)
		g.Expect(b.eval(g, `Math.round(`+card+`.getBoundingClientRect().left - `+tableBox+`.getBoundingClientRect().left)`)).To(BeEquivalentTo(0), "the card moved "+where)
		g.Expect(b.eval(g, `Math.round(`+card+`.getBoundingClientRect().width)`)).To(Equal(b.eval(g, tableBox+`.clientWidth`)), "the card is not as wide as the box "+where)
		g.Expect(b.eval(g, rule(changed))).To(Equal(`""|3px|`+vivid.(string)), "the change rule "+where)
		g.Expect(b.eval(g, rule(kept))).To(HavePrefix("none|"), "a row that did not change has a rule "+where)
		// The rule is what is drawn at the box's edge beside the changed row,
		// and a cell is under that point beside a row that did not change once
		// the box has scrolled.
		g.Expect(b.eval(g, `(() => { const r = `+changed+`.getBoundingClientRect(); return document.elementFromPoint(`+tableBox+`.getBoundingClientRect().left + 1, r.top + r.height / 2) === `+changed+`; })()`)).To(BeTrue(), "the rule is not at the box's edge "+where)
	}
	b.eval(g, kept+`.scrollIntoView({block: "center"}), true`)
	time.Sleep(300 * time.Millisecond)
	g.Expect(b.eval(g, `(() => { const r = `+kept+`.getBoundingClientRect(); return !!document.elementFromPoint(`+tableBox+`.getBoundingClientRect().left + 1, r.top + r.height / 2).closest("td, th"); })()`)).To(BeTrue(), "an unchanged row has no cell at the box's edge when scrolled")
}
