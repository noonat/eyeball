package server

import (
	"path/filepath"
	"testing"

	. "github.com/onsi/gomega"

	"github.com/noonat/eyeball/internal/api"
	"github.com/noonat/eyeball/internal/store"
	"github.com/noonat/eyeball/internal/view"
)

// answeredReview is a review whose round 1 holds five comments, at every level
// with one left unanswered, asked for changes, and answered by the agent.
type answeredReview struct {
	id   int64
	repo string
	// comments are round 1's comments by key.
	comments map[string]store.Comment
}

// openAnswered opens round 1 of a review with a code file and a document,
// writes the comments, asks for changes and answers four of them. Each body
// and reply holds a relative link, so the test can read which round it
// resolved against. Round 2 is not asked for.
func openAnswered(g *WithT, t *testing.T, f *fixture) answeredReview {
	g.THelper()
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	commitFile(g, repo, "d/g.md", "# G\n\nOne.\n")
	write(g, repo, "d/g.md", "# G\n\nOne changed.\n")
	id := f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Paths: []string{"a.txt", "d"}, Note: "First."}).Review.ID
	round := f.latestRound(g, t, id)
	out := answeredReview{id: id, repo: repo, comments: map[string]store.Comment{}}
	add := func(key string, nc store.NewComment) {
		nc.RoundID = round
		out.comments[key] = f.addComment(g, t, nc)
	}
	add("line", store.NewComment{Level: store.LevelLine, Path: "a.txt", StartLine: 2, EndLine: 2, Quoted: "two", Body: "Line [x](b.txt)"})
	add("passage", store.NewComment{Level: store.LevelPassage, Path: "d/g.md", StartLine: 3, EndLine: 3, Quoted: "One changed.", Body: "Passage [x](h.md)"})
	add("file", store.NewComment{Level: store.LevelFile, Path: "d/g.md", Body: "File [x](h.md)"})
	add("unanswered", store.NewComment{Level: store.LevelFile, Path: "a.txt", Body: "Nobody answers this."})
	add("review", store.NewComment{Level: store.LevelReview, Body: "Review [x](d/g.md)"})
	f.decide(g, t, id, store.VerdictChanges, "Four things.")
	replies := map[string]string{
		"line":    "Line reply [y](c.txt)",
		"passage": "Passage reply [y](i.md)",
		"file":    "File reply [y](i.md)",
		"review":  "Review reply [y](d/g.md)",
	}
	for key, reply := range replies {
		g.Expect(f.store.Reply(t.Context(), out.comments[key].ID, reply)).To(Succeed())
	}
	return out
}

// askAgain asks for the next round, with a change so the round has a diff.
func (a answeredReview) askAgain(g *WithT, t *testing.T, f *fixture, note string) {
	g.THelper()
	write(g, a.repo, "a.txt", "one\ntwo\n"+note+"\n")
	f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: a.repo}, Review: a.id, Note: note})
}

// answeredLines is each answered item as one line: where it is, what it
// quoted, and the HTML of the comment and of the reply.
func answeredLines(items []view.AnsweredItem) []string {
	var out []string
	for _, item := range items {
		out = append(out, item.Comment.Where+" | "+item.Comment.Quoted+" | "+item.Comment.HTML+" | "+item.Reply.HTML)
	}
	return out
}

func TestServer_Surface_answered(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	a := openAnswered(g, t, f)
	review := "/reviews/" + itoa(a.id)
	a.askAgain(g, t, f, "second")

	// Round 2 is the current round, so the reply's link resolves against the
	// round's own address, and the reviewer's against round 1.
	second := f.roundAt(g, review)
	g.Expect(second.Answered).NotTo(BeNil())
	g.Expect(second.Answered.Round).To(BeEquivalentTo(1))
	g.Expect(answeredLines(second.Answered.Items)).To(Equal([]string{
		"a.txt:2 | two | <p>Line <a href=\"" + review + "/rounds/1/files/b.txt\">x</a></p>\n | <p>Line reply <a href=\"" + review + "/files/c.txt\">y</a></p>\n",
		"d/g.md |  | <p>File <a href=\"" + review + "/rounds/1/files/d/h.md\">x</a></p>\n | <p>File reply <a href=\"" + review + "/files/d/i.md\">y</a></p>\n",
		"d/g.md:3 | One changed. | <p>Passage <a href=\"" + review + "/rounds/1/files/d/h.md\">x</a></p>\n | <p>Passage reply <a href=\"" + review + "/files/d/i.md\">y</a></p>\n",
		"This review |  | <p>Review <a href=\"" + review + "/rounds/1/files/d/g.md\">x</a></p>\n | <p>Review reply <a href=\"" + review + "/files/d/g.md\">y</a></p>\n",
	}), "the unanswered comment is not listed")
	for _, item := range second.Answered.Items {
		g.Expect(item.Comment.Href).To(BeEmpty())
		g.Expect(item.Comment.Editable).To(BeFalse())
		g.Expect(item.Reply.Body).NotTo(BeEmpty())
	}
	g.Expect(second.Answered.Items[0].Comment.Body).To(Equal("Line [x](b.txt)"))
	g.Expect(second.Answered.Items[0].Reply.Body).To(Equal("Line reply [y](c.txt)"))

	// A first round has nothing before it.
	g.Expect(f.roundAt(g, review+"/rounds/1").Answered).To(BeNil())

	// Round 2 gets its own answer, and round 3 shows that one and none of
	// round 1's. Once round 3 exists, round 2's links stay on round 2.
	f.decide(g, t, a.id, store.VerdictChanges, "More.")
	f.comment(g, t, a.id, "Own question.")
	comments := f.comments(g, t, f.latestRound(g, t, a.id))
	g.Expect(comments).To(HaveLen(1))
	g.Expect(f.store.Reply(t.Context(), comments[0].ID, "Round 2 reply [z](j.txt)")).To(Succeed())
	a.askAgain(g, t, f, "third")
	third := f.roundAt(g, review)
	g.Expect(third.Answered).NotTo(BeNil())
	g.Expect(third.Answered.Round).To(BeEquivalentTo(2))
	g.Expect(answeredLines(third.Answered.Items)).To(Equal([]string{
		"a.txt |  | <p>Own question.</p>\n | <p>Round 2 reply <a href=\"" + review + "/files/j.txt\">z</a></p>\n",
	}), "round 1's replies are one round too far back")
	closed := f.roundAt(g, review+"/rounds/2")
	g.Expect(closed.Answered).NotTo(BeNil())
	g.Expect(closed.Answered.Round).To(BeEquivalentTo(1))
	g.Expect(closed.Answered.Items).To(HaveLen(4))
	g.Expect(closed.Answered.Items[0].Reply.HTML).To(ContainSubstring(`href="` + review + `/rounds/2/files/c.txt"`))
	g.Expect(f.roundAt(g, review+"/rounds/1").Answered).To(BeNil())
}

func TestServer_Surface_answeredKeepsCounts(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	a := openAnswered(g, t, f)
	a.askAgain(g, t, f, "second")
	round := f.latestRound(g, t, a.id)
	f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelFile, Path: "a.txt", Body: "On the file."})
	f.addComment(g, t, store.NewComment{RoundID: round, Level: store.LevelReview, Body: "On the review."})

	second := f.roundAt(g, "/reviews/"+itoa(a.id))
	g.Expect(second.Answered).NotTo(BeNil())
	g.Expect(second.Answered.Items).To(HaveLen(4))
	g.Expect(second.Acting).NotTo(BeNil())
	g.Expect(second.Acting.Bar).NotTo(BeNil())
	g.Expect(second.Acting.Bar.Count).To(BeEquivalentTo(2), "only this round's comments count")
	g.Expect(commentLines(second.Acting.Comments)).To(Equal([]string{"This review | On the review."}))
	g.Expect(second.Comments).To(BeEmpty())
	g.Expect(second.Replies).To(BeEmpty(), "the answers are on round 1's own page")
	var own []string
	for _, body := range f.bodiesOf(g, second) {
		own = append(own, commentLines(body.Comments)...)
	}
	g.Expect(own).To(Equal([]string{"a.txt | On the file."}))
}

func TestServer_Surface_answeredLateReply(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	repo := gitRepo(g, filepath.Join(t.TempDir(), "harbor"))
	id := f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Paths: []string{"a.txt"}, Note: "First."}).Review.ID
	c := f.comment(g, t, id, "Why?")
	f.decide(g, t, id, store.VerdictChanges, "")
	write(g, repo, "a.txt", "one\ntwo\nthree\n")
	f.request(g, t, api.RequestBody{Caller: api.Caller{Dir: repo}, Review: id, Note: "Second."})
	before := f.roundAt(g, "/reviews/"+itoa(id))
	g.Expect(before.Answered).To(BeNil())

	// The agent answers after round 2 was asked for. The stream stamp moves, and
	// the view an open page refetches holds the answer.
	g.Expect(f.store.Reply(t.Context(), c.ID, "Late answer.")).To(Succeed())
	after := f.roundAt(g, "/reviews/"+itoa(id))
	g.Expect(after.Stamp).NotTo(Equal(before.Stamp))
	g.Expect(after.Answered).NotTo(BeNil())
	g.Expect(after.Answered.Items).To(HaveLen(1))
	g.Expect(after.Answered.Items[0].Reply.Body).To(Equal("Late answer."))
	g.Expect(after.Answered.Items[0].Comment.Body).To(Equal("Why?"))
}

func TestServer_Surface_answeredPassageOnCurrentRound(t *testing.T) {
	g := NewWithT(t)
	f := newFixture(g, t)
	a := openAnswered(g, t, f)

	// Round 1 is the current round and decided, and its passage comment is
	// drawn at its passage, so the list of replies is the one place its answer
	// is read.
	round := f.roundAt(g, "/reviews/"+itoa(a.id))
	g.Expect(round.Replies).To(HaveLen(4))
	var lines []string
	for _, r := range round.Replies {
		lines = append(lines, r.Where+" | "+r.Body+" | "+r.HTML)
	}
	files := "/reviews/" + itoa(a.id) + "/files/"
	g.Expect(lines).To(ConsistOf(
		"a.txt:2 | Line reply [y](c.txt) | <p>Line reply <a href=\""+files+"c.txt\">y</a></p>\n",
		"d/g.md:3 | Passage reply [y](i.md) | <p>Passage reply <a href=\""+files+"d/i.md\">y</a></p>\n",
		"d/g.md | File reply [y](i.md) | <p>File reply <a href=\""+files+"d/i.md\">y</a></p>\n",
		"This review | Review reply [y](d/g.md) | <p>Review reply <a href=\""+files+"d/g.md\">y</a></p>\n",
	))
}
