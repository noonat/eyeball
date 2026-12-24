//go:build browser

package server

import (
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	. "github.com/onsi/gomega"

	"github.com/noonat/eyeball/internal/api"
	"github.com/noonat/eyeball/internal/store"
)

// twoRounds opens a review whose round 1 holds two comments and was asked for
// changes, and asks for round 2. It returns the review and the comments.
func twoRounds(g *WithT, t *testing.T, f *fixture) (id int64, answered, unanswered store.Comment) {
	g.THelper()
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	me := api.Caller{Dir: repo}
	id = f.request(g, t, api.RequestBody{Caller: me, Paths: []string{"a.txt"}, Note: "first"}).Review.ID
	round := f.latestRound(g, t, id)
	answered = f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelFile, Path: "a.txt", Body: "Why two?"})
	unanswered = f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelReview, Body: "Nobody answers this."})
	f.decide(g, t, id, store.VerdictChanges, "")
	write(g, repo, "a.txt", "one\ntwo\nthree\n")
	f.request(g, t, api.RequestBody{Caller: me, Review: id, Note: "second"})
	return id, answered, unanswered
}

// Round 2 draws the comments the agent answered above its files, with the
// replies. A tap on an answered card opens nothing and leaves the bar as it was.
func TestServer_Surface_browserAnswered(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	id, answered, _ := twoRounds(g, t, f)
	g.Expect(f.s.db.Reply(t.Context(), answered.ID, "Because the test needs two lines.")).To(Succeed())
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector("#root #bar") && !!document.querySelector(".section.answered")`)

	g.Expect(b.eval(g, `document.querySelectorAll(".section.answered .comment").length`)).To(BeEquivalentTo(1), "the unanswered comment was drawn")
	g.Expect(b.eval(g, `document.querySelector(".section.answered h2").textContent`)).To(Equal("Answered from round 1 1"))
	g.Expect(b.eval(g, `document.querySelector(".section.answered .note.reply").textContent`)).To(ContainSubstring("Because the test needs two lines."))
	g.Expect(b.eval(g, `!!(document.querySelector(".section.answered").compareDocumentPosition(document.querySelector("details.file")) & Node.DOCUMENT_POSITION_FOLLOWING)`)).To(BeTrue(), "the section is not above the files")
	g.Expect(b.eval(g, `!!(document.querySelector(".section.answered").compareDocumentPosition(document.querySelector(".page > form.composer")) & Node.DOCUMENT_POSITION_FOLLOWING)`)).To(BeTrue(), "the section is not above the review's box")

	bar := b.eval(g, `document.querySelector("#bar").textContent`)
	forms := b.eval(g, `document.querySelectorAll("form.composer").length`)
	b.tap(g, ".section.answered .comment")
	b.tap(g, ".section.answered .note.reply")
	time.Sleep(500 * time.Millisecond)
	g.Expect(b.eval(g, `document.querySelectorAll("form.composer").length`)).To(Equal(forms), "a tap opened a composer")
	g.Expect(b.eval(g, `document.querySelectorAll(".section.answered textarea, .section.answered .acts").length`)).To(BeEquivalentTo(0))
	g.Expect(b.eval(g, `document.querySelector("#bar").textContent`)).To(Equal(bar), "a tap changed the bar")
}

// A reply the agent sends while round 2 is open is drawn with no reload.
func TestServer_Surface_browserAnsweredArrives(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	id, answered, _ := twoRounds(g, t, f)
	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector("#root #bar") && document.getElementById("offline").hidden === true`)
	g.Expect(b.eval(g, `!!document.querySelector(".section.answered")`)).To(BeFalse())
	b.eval(g, `window.__before = true`)

	g.Expect(f.s.db.Reply(t.Context(), answered.ID, "Late answer.")).To(Succeed())
	b.waitFor(g, `!!document.querySelector(".section.answered .note.reply")`)
	g.Expect(b.eval(g, `document.querySelector(".section.answered .note.reply").textContent`)).To(ContainSubstring("Late answer."))
	g.Expect(b.eval(g, `window.__before`)).To(BeTrue(), "the page reloaded")
}
