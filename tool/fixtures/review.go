package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cockroachdb/errors"

	"github.com/noonat/eyeball/internal/store"
)

// pageState is one review page, read through the API.
type pageState struct {
	// file is the name the state's files share, and world the world it is read
	// from.
	file, world string
	// address is the page's path and query.
	address func(ids map[string]int64) string
}

// reviewPages are the states of the review page. Each frame of the review
// sheet has one, or is the same page in another theme or with a control opened
// in the browser: a fold opened, a line selected, the composer open and the
// review box are the page of one of these with script on it.
var reviewPages = []pageState{
	// The frames "a second round", "a fold opened", "a changed list item" and
	// "what words cannot mark" are documents folded to what changed.
	{file: "review-doc", world: "review", address: pageOf("product", "")},
	{file: "review-doc-whole", world: "review", address: pageOf("product", "?against=base")},
	{file: "review-doc-round1", world: "review", address: pageOf("product", "/rounds/1")},
	{file: "review-code", world: "review", address: pageOf("upload", "")},
	{file: "review-approved", world: "review", address: pageOf("approved", "")},
	{file: "review-deferred", world: "review", address: pageOf("deferred", "")},
	{file: "review-held", world: "review", address: pageOf("held", "")},
	{file: "review-listed", world: "review", address: pageOf("listed", "")},
	{file: "review-fresh", world: "review", address: pageOf("fresh", "")},
	{file: "review-unmeasurable", world: "review", address: pageOf("lost", "")},
	{file: "review-abandoned", world: "review", address: pageOf("withdrawn", "")},
	{file: "review-markdown", world: "review", address: pageOf("markdown", "")},
	{file: "review-cards", world: "week", address: pageOf("status", "")},
	{file: "review-earlier", world: "week", address: pageOf("drain", "/rounds/1")},
	// Round 2 of a review whose round 1 comments the agent answered, at each
	// level, with one left unanswered.
	{file: "review-answered", world: "review", address: pageOf("answered", "")},
}

// pageOf is a review's page, with a suffix for a round or a query.
func pageOf(review, suffix string) func(ids map[string]int64) string {
	return func(ids map[string]int64) string {
		path, query, _ := strings.Cut(suffix, "?")
		if query != "" {
			query = "?" + query
		}
		return fmt.Sprintf("/reviews/%d%s%s", ids[review], path, query)
	}
}

// The files of the review world.
const (
	limitBefore = "package approved\n\nconst limit = 3\n"
	limitAfter  = "package approved\n\nconst limit = 5\n"
	guideBefore = "# Guide\n\n## Setup\n\nInstall the tool.\n\n## Usage\n\nRun it once.\n\n## Limits\n\nThere are none.\n"
	guideAfter  = "# Guide\n\n## Setup\n\nInstall the tool.\n\n## Usage\n\nRun it twice, then check the log.\n\n## Limits\n\nThere are none.\n"
	bigBefore   = "package deferred\n\n// Base is the first step.\nfunc Base() int { return 0 }\n"
	smallBefore = "package deferred\n\nconst name = \"small\"\n"
	smallAfter  = "package deferred\n\nconst name = \"smaller\"\n"
	heldBefore  = "package held\n\n// Base is the first step.\nfunc Base() int { return 0 }\n"
	tinyBefore  = "package held\n\nconst tiny = 1\n"
	tinyAfter   = "package held\n\nconst tiny = 2\n"
	formsBefore = "package forms\n\nfunc Run() error {\n\treturn nil\n}\n"
	formsAfter  = "package forms\n\nimport \"errors\"\n\nfunc Run() error {\n\treturn errors.New(\"later\")\n}\n"
	formsDocOld = "# Forms\n\nEvery form posts once.\n\nA retry sends the same key.\n\nThe last paragraph.\n"
	formsDocNew = "# Forms\n\nEvery form posts once.\n\nA retry sends the same key.\n\nA key that was stored stores nothing new.\n\nThe last paragraph.\n"
	freshDoc    = "# The plan\n\nThe first round has an empty base, so nothing is marked.\n\n## Steps\n\nWrite it. Read it. Ship it.\n"
	lostBefore  = "package lost\n\nconst a = 1\n"
	lostAfter   = "package lost\n\nconst a = 2\n"
	withdrawn   = "package withdrawn\n\nconst b = 2\n"
	answersBase = "package answers\n\nconst limit = 2\n\nconst wait = 10\n"
	answersOne  = "package answers\n\nconst limit = 3\n\nconst wait = 10\n"
	answersTwo  = "package answers\n\nconst limit = 5\n\nconst wait = 10\n"
	answersDocA = "# Answers\n\n## Limits\n\nThe limit is three.\n"
	answersDocB = "# Answers\n\n## Limits\n\nThe limit is five, and a retry waits ten seconds.\n"
	ladderGo    = "package ladder\n\n// Steps is how long each retry waits, in milliseconds.\nvar Steps = []int{100, 200, 400}\n"
)

// steps is n functions of two lines each, which a file grows by to move as
// many lines.
func steps(n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "// step%d is step %d.\nfunc step%d() int { return %d }\n", i, i, i, i)
	}
	return b.String()
}

// reviewWorld is the review page's states: a document in its second round, a
// code review, a decided one, a large one, a round whose base is gone and a
// review the agent withdrew.
func reviewWorld(ctx context.Context) (*world, error) {
	w, err := newWorld(ctx)
	if err != nil {
		return nil, err
	}
	if err := seedReview(w); err != nil {
		w.close()
		return nil, err
	}
	w.at = now
	return w, nil
}

// comment writes a comment on a round and keeps its id under a key the
// states name it by.
func (w *world) comment(r round, key string, nc store.NewComment) error {
	nc.RoundID = r.id
	c, err := w.db.AddComment(w.ctx, nc)
	if err != nil {
		return errors.Wrapf(err, "comment %s", key)
	}
	w.ids["comment:"+key] = c.ID
	return nil
}

// seedReview writes every project and review of the review world.
func seedReview(w *world) error {
	steps320, steps600 := steps(160), steps(300)
	listed := map[string]string{}
	changed := map[string]string{}
	for i := 1; i <= 12; i++ {
		name := fmt.Sprintf("internal/listed/f%02d.go", i)
		listed[name] = fmt.Sprintf("package listed\n\nconst f%d = 0\n", i)
		changed[name] = fmt.Sprintf("package listed\n\nconst f%d = %d\n", i, i)
	}
	files := map[string]string{
		"internal/upload/worker.go":   workerBefore,
		"internal/approved/limit.go":  limitBefore,
		"internal/deferred/big.go":    bigBefore,
		"internal/deferred/small.go":  smallBefore,
		"internal/deferred/guide.md":  guideBefore,
		"internal/held/gen.go":        heldBefore,
		"internal/held/tiny.go":       tinyBefore,
		"internal/forms/a.go":         formsBefore,
		"internal/forms/doc/forms.md": formsDocOld,
		"internal/withdrawn/w.go":     "package withdrawn\n",
		"internal/answers/limits.go":  answersBase,
	}
	for name, content := range listed {
		files[name] = content
	}
	harbor, err := w.repo("harbor", files)
	if err != nil {
		return err
	}

	// The product document: round 1 asked for changes on its comments and the
	// agent answered them, and round 2 waits with comments of its own.
	eyeball, err := w.repo("eyeball", map[string]string{"docs/product.md": productStart, "docs/voice.md": "# Voice\n\nPlain, simple English.\n"})
	if err != nil {
		return err
	}
	w.ago(8 * time.Hour)
	if err := w.edit(eyeball, map[string]string{"docs/product.md": productOne, "docs/stock.md": stockOne}); err != nil {
		return err
	}
	paths := []string{"docs/product.md", "docs/stock.md"}
	first, err := w.open(eyeball, "product", "spec/012-surface", "Product doc, second pass", "First pass at the widening section.", paths, nil)
	if err != nil {
		return err
	}
	w.ago(7 * time.Hour)
	if err := w.comment(first, "product-review", store.NewComment{Level: store.LevelReview, Body: "The widening section reads as a list of buttons. Say what the reader is trying to do."}); err != nil {
		return err
	}
	if err := w.comment(first, "product-file", store.NewComment{Level: store.LevelFile, Path: "docs/product.md", Quoted: "Open questions", Body: "Move the base question out of here."}); err != nil {
		return err
	}
	w.ago(6 * time.Hour)
	if err := w.changes(first); err != nil {
		return err
	}
	w.ago(5 * time.Hour)
	if err := w.db.Reply(w.ctx, w.ids["comment:product-review"], "The section now opens with the reader's goal."); err != nil {
		return err
	}
	w.ago(12 * time.Minute)
	if err := w.edit(eyeball, map[string]string{"docs/product.md": productTwo, "docs/stock.md": stockTwo}); err != nil {
		return err
	}
	second, err := w.next(eyeball, "product", first, "Both comments from round 1 are done.")
	if err != nil {
		return err
	}
	w.ago(10 * time.Minute)
	if err := w.comment(second, "product-passage", store.NewComment{Level: store.LevelPassage, Path: "docs/product.md", StartLine: 7, EndLine: 7, Quoted: "**From a hunk to the whole file**, with the change still marked in place.", Body: "Name the control here."}); err != nil {
		return err
	}
	if err := w.comment(second, "product-second", store.NewComment{Level: store.LevelReview, Body: "Good. Check the links in See also."}); err != nil {
		return err
	}

	// A code review waiting, with a comment at each level.
	w.ago(61 * time.Minute)
	if err := w.edit(harbor, map[string]string{"internal/upload/worker.go": workerAfter, "internal/upload/backoff.go": backoffGo}); err != nil {
		return err
	}
	note := "The worker retries three times with backoff, then gives up and records the failure on the job."
	upload, err := w.open(harbor, "upload", "feat/upload-retry", "Upload worker and its retry ladder", note, []string{"internal/upload"}, nil)
	if err != nil {
		return err
	}
	w.ago(30 * time.Minute)
	if err := w.comment(upload, "upload-line", store.NewComment{Level: store.LevelLine, Path: "internal/upload/worker.go", StartLine: 13, EndLine: 13, Quoted: "\t\tif err := w.send(ctx); err == nil {", Body: "What does send return on a cancelled context?"}); err != nil {
		return err
	}
	if err := w.comment(upload, "upload-file", store.NewComment{Level: store.LevelFile, Path: "internal/upload/backoff.go", Body: "Is thirty seconds long enough for a cold connection?"}); err != nil {
		return err
	}
	if err := w.comment(upload, "upload-review", store.NewComment{Level: store.LevelReview, Body: "Add a test for the give-up path."}); err != nil {
		return err
	}

	// An approved review with a comment sent with the verdict and one after it.
	w.ago(3 * time.Hour)
	if err := w.edit(harbor, map[string]string{"internal/approved/limit.go": limitAfter}); err != nil {
		return err
	}
	approved, err := w.open(harbor, "approved", "fix/limit", "Raise the retry limit", "The limit goes from three to five.", []string{"internal/approved"}, nil)
	if err != nil {
		return err
	}
	w.ago(2 * time.Hour)
	if err := w.comment(approved, "approved-sent", store.NewComment{Level: store.LevelFile, Path: "internal/approved/limit.go", Body: "Fine, if the backoff caps at thirty seconds."}); err != nil {
		return err
	}
	w.ago(time.Hour)
	if err := w.db.Decide(w.ctx, approved.id, store.VerdictApprove, "Approved with the cap in mind."); err != nil {
		return err
	}
	w.ago(40 * time.Minute)
	if err := w.comment(approved, "approved-late", store.NewComment{Level: store.LevelReview, Body: "One more thing: log the limit at startup."}); err != nil {
		return err
	}

	// A deferred round: a document, a file past the line threshold and a small
	// one, each with comments.
	w.ago(90 * time.Minute)
	if err := w.edit(harbor, map[string]string{
		"internal/deferred/big.go":   bigBefore + steps320,
		"internal/deferred/small.go": smallAfter,
		"internal/deferred/guide.md": guideAfter,
	}); err != nil {
		return err
	}
	deferred, err := w.open(harbor, "deferred", "feat/steps", "Generated steps and a guide", "A long file of steps, a guide that says how to run them and a rename.", []string{"internal/deferred"}, nil)
	if err != nil {
		return err
	}
	w.ago(80 * time.Minute)
	if err := w.comment(deferred, "deferred-line", store.NewComment{Level: store.LevelLine, Path: "internal/deferred/big.go", StartLine: 6, EndLine: 6, Quoted: "func step1() int { return 1 }", Body: "Generate these."}); err != nil {
		return err
	}
	if err := w.comment(deferred, "deferred-file", store.NewComment{Level: store.LevelFile, Path: "internal/deferred/small.go", Body: "Keep the old name."}); err != nil {
		return err
	}
	if err := w.comment(deferred, "deferred-passage", store.NewComment{Level: store.LevelPassage, Path: "internal/deferred/guide.md", StartLine: 9, EndLine: 9, Quoted: "Run it twice, then check the log.", Body: "Which log?"}); err != nil {
		return err
	}

	// A held card: one file moved past the card limit.
	w.ago(100 * time.Minute)
	if err := w.edit(harbor, map[string]string{"internal/held/gen.go": heldBefore + steps600, "internal/held/tiny.go": tinyAfter}); err != nil {
		return err
	}
	if _, err := w.open(harbor, "held", "feat/generated", "A generated file", "The generator's output, checked in.", []string{"internal/held"}, nil); err != nil {
		return err
	}

	// A round of twelve files, which gets a list.
	w.ago(110 * time.Minute)
	if err := w.edit(harbor, changed); err != nil {
		return err
	}
	if _, err := w.open(harbor, "listed", "chore/constants", "Twelve constants", "Each constant takes its number.", []string{"internal/listed"}, nil); err != nil {
		return err
	}

	// A review the agent withdrew, with a comment on it.
	w.ago(5 * time.Hour)
	if err := w.edit(harbor, map[string]string{"internal/withdrawn/w.go": withdrawn}); err != nil {
		return err
	}
	gone, err := w.open(harbor, "withdrawn", "feat/never", "A change nobody needs now", "Superseded.", []string{"internal/withdrawn"}, nil)
	if err != nil {
		return err
	}
	w.ago(4 * time.Hour)
	if err := w.comment(gone, "withdrawn-note", store.NewComment{Level: store.LevelReview, Body: "Is this still wanted?"}); err != nil {
		return err
	}
	w.ago(3 * time.Hour)
	if err := w.db.Abandon(w.ctx, w.ids["withdrawn"]); err != nil {
		return err
	}

	// A review with nothing on it yet. No page reads it now that the form
	// routes are gone, and it stays so the reviews opened after it keep their ids,
	// which the fixtures hold in their addresses.
	w.ago(20 * time.Minute)
	if err := w.edit(harbor, map[string]string{"internal/forms/a.go": formsAfter, "internal/forms/doc/forms.md": formsDocNew}); err != nil {
		return err
	}
	if _, err := w.open(harbor, "forms", "feat/forms", "Forms post once", "Every form posts once and a retry sends the same key.", []string{"internal/forms"}, nil); err != nil {
		return err
	}

	// A review nothing can be compared for: its repository is gone.
	lost, err := w.repo("vanished", map[string]string{"lost.go": lostBefore})
	if err != nil {
		return err
	}
	w.ago(15 * time.Minute)
	if err := w.edit(lost, map[string]string{"lost.go": lostAfter}); err != nil {
		return err
	}
	if _, err := w.open(lost, "lost", "fix/lost", "A change in a repository that is gone", "The repository moved.", []string{"lost.go"}, nil); err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join(lost.root, ".git")); err != nil {
		return errors.WithStack(err)
	}

	// A new document on its own, in a first round.
	w.ago(25 * time.Minute)
	if err := w.edit(eyeball, map[string]string{"docs/plan.md": freshDoc}); err != nil {
		return err
	}
	if _, err := w.open(eyeball, "fresh", "spec/013-plan", "A new plan", "The plan, as a document.", []string{"docs/plan.md"}, nil); err != nil {
		return err
	}

	// A decided review whose note, comments, verdict note and reply are
	// written in Markdown. It is decided so that it adds nothing to the count
	// of reviews that wait, which every other view of this world shows.
	w.ago(6 * time.Hour)
	if err := w.edit(harbor, map[string]string{"internal/ladder/ladder.go": ladderGo}); err != nil {
		return err
	}
	ladder, err := w.open(harbor, "markdown", "feat/ladder", "A retry ladder in Markdown", "Adds the **ladder**, in two parts:\n\n- the steps, in `ladder.go`\n- a cap, which is [still open](internal/ladder/ladder.go)", []string{"internal/ladder"}, nil)
	if err != nil {
		return err
	}
	w.ago(5 * time.Hour)
	if err := w.comment(ladder, "markdown-review", store.NewComment{Level: store.LevelReview, Body: "The shape is right. The numbers are the open question.\n\n- `backoff` starts at 100ms and doubles\n- the ladder is in [ladder.go](internal/ladder/ladder.go)"}); err != nil {
		return err
	}
	if err := w.comment(ladder, "markdown-file", store.NewComment{Level: store.LevelFile, Path: "internal/ladder/ladder.go", Body: "Use a `time.Duration`, not a bare int. See [the Go docs](https://pkg.go.dev/time#Duration)."}); err != nil {
		return err
	}
	w.ago(4 * time.Hour)
	if err := w.db.Decide(w.ctx, ladder.id, store.VerdictChanges, "Two things before this ships:\n\n1. Cap the wait.\n2. Add a test in `ladder_test.go`."); err != nil {
		return err
	}
	w.ago(3 * time.Hour)
	if err := w.db.Reply(w.ctx, w.ids["comment:markdown-review"], "Capped at `30s`, and the steps are in [ladder.go](internal/ladder/ladder.go)."); err != nil {
		return err
	}

	return seedAnswered(w, harbor)
}

// seedAnswered writes a review last in the world, so no id above moves. Its
// round 1 asked for changes at every level, the agent answered four comments
// and left a fifth, and round 2 is approved so that it adds nothing to the
// count of reviews that wait.
func seedAnswered(w *world, harbor project) error {
	w.ago(9 * time.Hour)
	if err := w.edit(harbor, map[string]string{"internal/answers/limits.go": answersOne, "internal/answers/limits.md": answersDocA}); err != nil {
		return err
	}
	paths := []string{"internal/answers"}
	first, err := w.open(harbor, "answered", "feat/answers", "Limits and the notes on them", "The limit and the wait, with a note on each.", paths, nil)
	if err != nil {
		return err
	}
	w.ago(8 * time.Hour)
	writes := []func() error{
		func() error {
			return w.comment(first, "answered-line", store.NewComment{Level: store.LevelLine, Path: "internal/answers/limits.go", StartLine: 3, EndLine: 3, Quoted: "const limit = 3", Body: "Three is low for a cold connection. Why not five?"})
		},
		func() error {
			return w.comment(first, "answered-passage", store.NewComment{Level: store.LevelPassage, Path: "internal/answers/limits.md", StartLine: 5, EndLine: 5, Quoted: "The limit is three.", Body: "Say what the limit counts."})
		},
		func() error {
			return w.comment(first, "answered-file", store.NewComment{Level: store.LevelFile, Path: "internal/answers/limits.go", Body: "Name the wait's unit, see [the notes](limits.md)."})
		},
		func() error {
			return w.comment(first, "answered-review", store.NewComment{Level: store.LevelReview, Body: "Add a test for the new limit."})
		},
		func() error {
			return w.comment(first, "answered-open", store.NewComment{Level: store.LevelLine, Path: "internal/answers/limits.go", StartLine: 5, EndLine: 5, Quoted: "const wait = 10", Body: "Is ten seconds enough?"})
		},
	}
	for _, step := range writes {
		if err := step(); err != nil {
			return err
		}
	}
	w.ago(7 * time.Hour)
	if err := w.changes(first); err != nil {
		return err
	}
	w.ago(6 * time.Hour)
	reply := func(key, body string) error {
		return w.db.Reply(w.ctx, w.ids["comment:"+key], body)
	}
	answers := []func() error{
		func() error {
			return reply("answered-line", "The limit is **five** now. Three failed on a cold connection in the logs.")
		},
		func() error {
			return reply("answered-passage", "The note says the limit counts attempts, and it links the [code](limits.go).")
		},
		func() error {
			return reply("answered-file", "The wait is in seconds, and the constant says so in its name.")
		},
		func() error {
			return reply("answered-review", "Added `TestLimit`, which fails at three attempts.")
		},
	}
	for _, step := range answers {
		if err := step(); err != nil {
			return err
		}
	}
	w.ago(5 * time.Hour)
	if err := w.edit(harbor, map[string]string{"internal/answers/limits.go": answersTwo, "internal/answers/limits.md": answersDocB}); err != nil {
		return err
	}
	second, err := w.next(harbor, "answered", first, "The limit is five, the notes say what it counts, and a test covers it.")
	if err != nil {
		return err
	}
	// Last in the world, so no id moves. Round 2 reads limit 3 as a removed
	// row against round 1. The first comment is made on it in that comparison
	// and sits under the row. The second was made against the base and the
	// third is a file comment quoting the line, as one stored before the old
	// line was kept, so both are listed at the file's foot.
	w.ago(270 * time.Minute)
	removed := []store.NewComment{
		{Level: store.LevelFile, Path: "internal/answers/limits.go", OldLine: 3, Quoted: "const limit = 3", Body: "Was three ever measured, or was it a guess?"},
		{Level: store.LevelFile, Path: "internal/answers/limits.go", OldLine: 3, OldBase: true, Quoted: "const limit = 2", Body: "The same question, asked against the base."},
		{Level: store.LevelFile, Path: "internal/answers/limits.go", Quoted: "const limit = 3", Body: "Stored before the old line was kept."},
	}
	for i, nc := range removed {
		if err := w.comment(second, fmt.Sprintf("answered-removed-%d", i+1), nc); err != nil {
			return err
		}
	}
	w.ago(4 * time.Hour)
	return w.db.Decide(w.ctx, second.id, store.VerdictApprove, "Good.")
}
