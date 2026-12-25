//go:build browser

package server

import (
	"net/http/httptest"
	"testing"
	"time"

	. "github.com/onsi/gomega"
)

// A comment made on a removed row stays under it, on the page as sent and after
// a reload, and is among the file's own comments, labeled, when the same round
// is read against the other comparison.
func TestServer_Surface_browserRemovedLine(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	id := removedLineReview(g, t, f)
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector("#root details.file tr[data-old='2']")`)

	// Round 1 read "one" and "two"; round 2 reads "ONE", so both are removed
	// rows against the previous round.
	row := `document.querySelector("details.file tr[data-old='2']")`
	thread := row + `.nextElementSibling`
	b.eval(g, row+`.scrollIntoView({block: "center"}), true`)
	time.Sleep(300 * time.Millisecond)
	b.tap(g, "details.file tr[data-old='2'] .sign")
	b.waitFor(g, `!!document.querySelector("tr.thread form.composer textarea")`)
	g.Expect(b.eval(g, thread+`.matches("tr.thread")`)).To(BeTrue(), "the composer opens under the row")
	b.typeInto(g, "tr.thread form.composer textarea", "Why drop two?")
	b.eval(g, `document.querySelector("tr.thread form.composer button[type=submit]").click()`)
	b.waitFor(g, `!document.querySelector("tr.thread form.composer")`)
	b.waitFor(g, thread+`?.querySelectorAll(".comment:not([data-sending])").length === 1`)
	g.Expect(b.eval(g, thread+`.matches("tr.thread")`)).To(BeTrue(), "the card is under its row")
	g.Expect(b.eval(g, thread+`.querySelector(".where").textContent`)).To(Equal("a.txt, removed line 2 of round 1"))
	g.Expect(b.eval(g, `document.querySelectorAll("details.file > .comment, details.file [id^='comments-'] .comment").length`)).To(BeEquivalentTo(0), "the card is also at the file's foot")

	// The server draws it in the same place.
	b.navigate(g, srv.URL+"/reviews/"+itoa(id))
	b.waitFor(g, thread+`?.querySelector(".comment p")?.textContent === "Why drop two?"`)
	g.Expect(b.eval(g, thread+`.matches("tr.thread")`)).To(BeTrue())
	g.Expect(b.eval(g, `document.querySelectorAll("[id^='comments-'] .comment").length`)).To(BeEquivalentTo(0))

	// Against the base, row 2 does not exist, and the comment is among the
	// file's own with its label.
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"?against=base")
	b.waitFor(g, `!!document.querySelector("#root details.file tr[data-old='1']")`)
	g.Expect(b.eval(g, `document.querySelectorAll("details.file tr.thread").length`)).To(BeEquivalentTo(0))
	g.Expect(b.eval(g, `document.querySelector("details.file [id^='comments-'] .where").textContent`)).To(Equal("a.txt, removed line 2 of round 1"))

	// A comment sent from the base's own page sits under its row there.
	base := `document.querySelector("details.file tr[data-old='1']")`
	b.eval(g, base+`.scrollIntoView({block: "center"}), true`)
	time.Sleep(300 * time.Millisecond)
	b.tap(g, "details.file tr[data-old='1'] .sign")
	b.waitFor(g, `!!document.querySelector("tr.thread form.composer textarea")`)
	b.typeInto(g, "tr.thread form.composer textarea", "Why drop one?")
	b.eval(g, `document.querySelector("tr.thread form.composer button[type=submit]").click()`)
	b.waitFor(g, base+`.nextElementSibling?.querySelectorAll(".comment:not([data-sending])").length === 1`)
	g.Expect(b.eval(g, base+`.nextElementSibling.matches("tr.thread")`)).To(BeTrue(), "the card is under its row on the base's page")
	g.Expect(b.eval(g, base+`.nextElementSibling.querySelector(".where").textContent`)).To(Equal("a.txt, removed line 1 of the base"))
}
