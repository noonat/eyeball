//go:build browser

package server

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/onsi/gomega"

	"github.com/noonat/eyeball/internal/api"
	"github.com/noonat/eyeball/internal/store"
)

// A card under the line or passage it quotes has no quote, and the same cards
// read from an earlier round, away from their text, have it, with the long one
// cut to three lines. The wire carries the quote either way, so the page alone
// decides which card shows it.
func TestServer_Surface_browserQuotesByPlace(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	commitFile(g, repo, "d/g.md", "# G\n\nOne.\n")
	// One paragraph of eight source lines is one passage, so the comment on it
	// is drawn under it.
	var items []string
	for i := range 8 {
		items = append(items, "Item "+itoa(int64(i+1))+" has enough words in it to need a second line when it is wrapped.")
	}
	long := strings.Join(items, "\n")
	write(g, repo, "d/g.md", "# G\n\n"+long+"\n")
	me := api.Caller{Dir: repo}
	id := f.request(g, t, api.RequestBody{Caller: me, Paths: []string{"a.txt", "d"}, Note: "First."}).Review.ID
	round := f.latestRound(g, t, id)
	f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelLine, Path: "a.txt", StartLine: 2, EndLine: 2, Quoted: "two", Body: "Why two?"})
	f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelPassage, Path: "d/g.md", StartLine: 3, EndLine: 10, Quoted: long, Body: "Too many items."})

	srv := httptest.NewServer(f.s.LoopbackSurface(browserToken))
	t.Cleanup(srv.Close)
	b := openBrowser(g, t)
	b.phone(g)
	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"#token="+browserToken)
	b.waitFor(g, `!!document.querySelector("tr.thread .comment") && !!document.querySelector(".prose .comment, .filebody .comment")`)
	g.Expect(b.eval(g, `document.querySelectorAll(".comment").length`)).To(BeEquivalentTo(2))
	g.Expect(b.eval(g, `document.querySelectorAll(".comment blockquote.quoted").length`)).To(BeEquivalentTo(0), "a card under its text shows a quote")

	f.decide(g, t, id, store.VerdictChanges, "")
	write(g, repo, "a.txt", "one\ntwo\nthree\n")
	f.request(g, t, api.RequestBody{Caller: me, Review: id, Note: "Second."})

	b.navigate(g, srv.URL+"/reviews/"+itoa(id)+"/rounds/1")
	b.waitFor(g, `document.querySelectorAll(".section .comment blockquote.quoted").length === 2`)
	g.Expect(b.eval(g, `document.querySelectorAll("tr.thread .comment, .filebody .comment").length`)).To(BeEquivalentTo(0), "the cards are away from their text")
	quotes := `[...document.querySelectorAll(".section .comment blockquote.quoted")]`
	g.Expect(b.eval(g, quotes+`.map((q) => q.querySelector(".text").textContent).join("|")`)).To(ContainSubstring("two"))
	short := quotes + `.find((q) => q.querySelector(".text").textContent === "two")`
	cut := quotes + `.find((q) => q.querySelector(".text").textContent.startsWith("Item 1"))`
	g.Expect(b.eval(g, short+`.querySelector("button") === null`)).To(BeTrue(), "a short quote has a button")
	g.Expect(b.eval(g, cut+`.querySelector("button")?.textContent`)).To(Equal("Show more"))
	g.Expect(b.eval(g, `(() => { const t = `+cut+`.querySelector(".text"); return t.scrollHeight > t.clientHeight; })()`)).To(BeTrue(), "the long quote is not cut")
	g.Expect(b.eval(g, `(() => { const t = `+cut+`.querySelector(".text"); return Math.round(t.clientHeight / parseFloat(getComputedStyle(t).lineHeight)); })()`)).To(BeEquivalentTo(3))
}
