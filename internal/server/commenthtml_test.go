package server

import (
	"path/filepath"
	"testing"

	. "github.com/onsi/gomega"

	"github.com/noonat/eyeball/internal/api"
	"github.com/noonat/eyeball/internal/store"
)

func Test_commentHTMLResolvesLinks(t *testing.T) {
	g := NewWithT(t)
	body := "[sibling](b.md) and [up](../c.md) and [root](/d.md)"

	g.Expect(commentHTML(7, 2, true, "docs/a.md", body)).To(Equal(
		`<p><a href="/reviews/7/files/docs/b.md">sibling</a> and <a href="/reviews/7/files/c.md">up</a> and <a href="/reviews/7/files/d.md">root</a></p>`+"\n",
	), "a link resolves against the commented file's directory, to the round's file page")
	g.Expect(commentHTML(7, 2, false, "docs/a.md", "[x](b.md)")).To(ContainSubstring(`href="/reviews/7/rounds/2/files/docs/b.md"`), "an earlier round's links stay on that round")
	g.Expect(commentHTML(7, 2, true, "", "[x](docs/b.md)")).To(ContainSubstring(`href="/reviews/7/files/docs/b.md"`), "a review-level comment resolves against the project root")
	g.Expect(noteHTML(7, 2, true, "[x](docs/b.md)")).To(ContainSubstring(`href="/reviews/7/files/docs/b.md"`), "a note resolves against the project root")
}

// The views resolve a comment's links against its own file's directory, or the
// project's root for a review-level comment, a reply, and a verdict note.
func TestServer_Surface_commentLinks(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	write(g, repo, "d/a.txt", "one\n")
	id := f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Paths: []string{"d/a.txt"}, Note: "[n](d/a.txt)"}).Review.ID
	roundID := f.latestRound(g, t, id)
	onFile := f.addComment(g, t, store.NewComment{RoundID: roundID, Level: store.LevelFile, Path: "d/a.txt", Body: "[x](b.txt)"})
	f.addComment(g, t, store.NewComment{RoundID: roundID, Level: store.LevelReview, Body: "[x](b.txt)"})
	f.decide(g, t, id, store.VerdictChanges, "[z](d/a.txt)")
	g.Expect(f.store.Reply(t.Context(), onFile.ID, "[y](c.txt)")).To(Succeed())

	round := f.roundAt(g, "/reviews/"+itoa(id))
	file := f.bodiesOf(g, round)["d/a.txt"]
	g.Expect(file.Comments[0].HTML).To(ContainSubstring(`href="/reviews/` + itoa(id) + `/files/d/b.txt"`))
	g.Expect(round.Acting.Comments[0].HTML).To(ContainSubstring(`href="/reviews/` + itoa(id) + `/files/b.txt"`))
	g.Expect(round.Replies[0].HTML).To(ContainSubstring(`href="/reviews/` + itoa(id) + `/files/d/c.txt"`))
	g.Expect(round.Note).To(ContainSubstring(`href="/reviews/` + itoa(id) + `/files/d/a.txt"`))
	g.Expect(round.Decided.Note).To(ContainSubstring(`href="/reviews/` + itoa(id) + `/files/d/a.txt"`))

	// Once the review moves on, round 1's comments are listed without a way
	// to change them, and its links stay on round 1.
	f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Review: id, Note: "second"})
	earlier := "/reviews/" + itoa(id) + "/rounds/1/files/"
	round = f.roundAt(g, "/reviews/"+itoa(id)+"/rounds/1")
	g.Expect(round.Comments).To(HaveLen(2))
	g.Expect(round.Comments[0].HTML).To(ContainSubstring(`href="` + earlier + `d/b.txt"`))
	g.Expect(round.Comments[1].HTML).To(ContainSubstring(`href="` + earlier + `b.txt"`))
	g.Expect(round.Replies[0].HTML).To(ContainSubstring(`href="` + earlier + `d/c.txt"`))
	g.Expect(round.Note).To(ContainSubstring(`href="` + earlier + `d/a.txt"`))
	g.Expect(round.Decided.Note).To(ContainSubstring(`href="` + earlier + `d/a.txt"`))
}
