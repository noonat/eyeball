package server

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cockroachdb/errors"
	"github.com/noonat/eyeball/internal/api"
	"github.com/noonat/eyeball/internal/capture"
	"github.com/noonat/eyeball/internal/kind"
	"github.com/noonat/eyeball/internal/render"
	"github.com/noonat/eyeball/internal/store"
)

// A round sends every file's body with the page up to these sizes. Past
// either, each card opens empty and asks for its body as it nears the screen,
// since a few hundred lines cost less than a round trip each and four thousand
// do not. Both numbers are product.md's old threshold for collapsing a review,
// kept as the line between sending and deferring.
const (
	maxSentFiles = 10
	maxSentLines = 300
)

// A file that moved more lines than this, added and removed together, holds
// its body behind a line naming its size and Load anyway. A lock file or a
// generated file is usually skimmed, and loading one by accident means
// scrolling past all of it. Five hundred is the owner's guess, from
// 2026-10-07, written down to be corrected.
const maxCardLines = 500

// heldHint says why a held card shows no body.
var heldHint = fmt.Sprintf("Past the %d a card shows on its own.", maxCardLines)

// A round past this many files gets a list of them above the cards, each a
// link to its card. It is for finding a file, so lines do not count. Ten is
// product.md's guess.
const maxUnlistedFiles = 10

// reviewPage is what the view of one round is built from.
type reviewPage struct {
	// ID is the review's id.
	ID int64
	// Title, Project and Agent say what the review is and where it came from.
	Title, Project, Agent string
	// ProjectHref is the project's view, which the brief's project links to.
	ProjectHref string
	// Round is the round's number.
	Round int
	// Abandoned says the agent withdrew the review, which no round's verdict
	// records.
	Abandoned bool
	// Waiting is how long the round has been asked for, which the page shows
	// while it has no verdict.
	Waiting string
	// Decided is the verdict, and nil while the round waits.
	Decided *decidedView
	// Note is the agent's brief, rendered from its Markdown.
	Note string
	// Files, Added and Removed are the totals of the files shown.
	Files, Added, Removed string
	// Against is the control choosing what the change is measured against,
	// and nil on a first round, which has only its base.
	Against *againstControl
	// Shown is every in-scope file that moved, in path order.
	Shown []fileView
	// Listed says a list of the files, linking to their cards, comes before
	// them.
	Listed bool
	// Fresh is the one file shown, rendered on the page rather than in a
	// card, where the round shows one markdown file whose old side has no
	// blocks. It is nil otherwise.
	Fresh *fileView
	// Comments are the comments that belong to no file shown: the review-level
	// ones, and any on a file this comparison does not show. On an earlier
	// round they are every comment, listed before the files as the tearout
	// lists them.
	Comments []commentView
	// Replies are the comments the agent has answered, each with its answer.
	Replies []commentView
	// Answered is the previous round's comments the agent replied to, and is
	// nil on a first round and where none was answered.
	Answered *answeredView
	// Earlier lists the rounds before this one, on the current round only.
	Earlier []earlierRound
	// Closed says an earlier round is closed and which round is current, and
	// is empty on the current round.
	Closed string
	// AllFiles is the tree's root at this round, keeping the page's
	// comparison.
	AllFiles string
	// Acting is what the reviewer can do on the page, and nil on a round
	// nothing more can be said on.
	Acting *actingView
	// Stream and Stamp are the live stream this page opens and the stamp it
	// was rendered at, which the client compares with what the stream sends.
	Stream, Stamp string
	// Place keys where a reader was on this page: the review, the round and
	// the comparison. The address is no key, since the current round answers
	// at two.
	Place string
	// Unmeasurable says why nothing could be compared, where git can no
	// longer read the round's base, and is empty otherwise. The files are then
	// shown as the round captured them.
	Unmeasurable string
}

// actingView is what the reviewer can do on the current round: comment and
// decide while it is open, or add a late comment once it is decided.
type actingView struct {
	// Review and Round are what every write names.
	Review int64
	Round  int
	// State is "open" on an undecided round and "late" on a decided one. The
	// client reads it to know whether a tap opens a composer.
	State string
	// Against is the page's comparison, which a removed row's quote needs.
	Against string
	// List is the review-level comments, where that box's answers go.
	List listView
	// Bar is the decision bar, and nil once the round is decided.
	Bar *barView
}

// answeredView is the section of a round that shows the answers to the round
// before it.
type answeredView struct {
	// Round is the earlier round's number.
	Round int
	// Items are the answered comments, in the store's order.
	Items []answeredItem
}

// answeredItem is one comment of the earlier round with the agent's reply.
type answeredItem struct {
	// Comment is the reviewer's comment, rendered against the round it was
	// written on.
	Comment commentView
	// Reply is the agent's answer, rendered against the round the page shows.
	Reply commentView
}

// earlierRound is one row of the list of earlier rounds.
type earlierRound struct {
	// Href is the round's page.
	Href string
	// Label names the round and its verdict.
	Label string
	// Age is how long ago it was decided.
	Age string
}

// decidedView is a round's verdict as the page shows it.
type decidedView struct {
	// Approved says which verdict it was.
	Approved bool
	// Pill is the brief's state pill: the verdict and how long ago it went
	// out, or the verdict alone on a closed round.
	Pill string
	// Sentence says what went out with it and when.
	Sentence string
	// Note is the verdict note, rendered from its Markdown, and empty for none.
	Note string
}

// againstControl is the two-link control the tearout labels "Since round N"
// and "Whole review".
type againstControl struct {
	// Previous is the label of the previous-round link.
	Previous string
	// Base says the whole review is shown rather than the latest change.
	Base bool
}

// fileView is one file of a round.
type fileView struct {
	// Path is the file's path.
	Path string
	// Added and Removed are its lines each way.
	Added, Removed string
	// Diff is its rows, or the flag saying why it has none.
	Diff render.File
	// IsDocument says the file is shown as a document rather than as rows.
	IsDocument bool
	// Parts are the same document as a list, which the view sends.
	Parts []render.Part
	// PassageCards are the comments under each passage, keyed by its range,
	// on the current round.
	PassageCards map[[2]int][]cardView
	// Rendered is the file shown as itself, a page in its frame, or the line
	// naming a file the surface does not show, and nil for rows or a
	// document.
	Rendered *rendering
	// Whole is the file's own page, where it is shown whole, keeping the
	// page's comparison.
	Whole string
	// RawDiff is a document's Source view on its own page, keeping the page's
	// comparison, and empty for a file shown as rows.
	RawDiff string
	// Comments are the round's comments on it.
	Comments []commentView
	// List holds them as cards on the current round, where a composer's
	// answer replaces it, and is nil elsewhere.
	List *listView
	// Slot is the element id a tapped line's composer is swapped into, and
	// empty where no composer opens.
	Slot string
	// Mode is the line saying the file's mode changed, or that an added file
	// is not a regular one, and empty otherwise.
	Mode string
	// Unmeasured says the file has no counts, because nothing could be
	// compared, and Deleted that the round captured it as deleted.
	Unmeasured, Deleted bool
	// Threads are the line comments on the current round, keyed by the new
	// side's line number, each shown in a row under its line.
	Threads map[int]*threadView
	// RemovedThreads are the comments made on a removed row, keyed by the
	// row's number on the old side, each shown in a row under it.
	RemovedThreads map[int]*threadView
	// Deferred says the card renders with an empty body, which BodyHref
	// answers once the card nears the screen. A large review would otherwise
	// send every body with the page.
	Deferred bool
	// Held is the lines the file moved, written out, where that is past
	// maxCardLines and the card shows Load anyway in place of its body, and
	// empty otherwise. HeldHint says why.
	Held, HeldHint string
	// BodyHref is the card's body on its own, which a deferred card asks for
	// and Load anyway fetches.
	BodyHref string
}

// CardID is the element id of the file's card, which the list of files links
// to.
func (f fileView) CardID() string {
	return "file-" + pathKey(f.Path)
}

// SkeletonHunks is how many hunk headers a deferred card's body will hold,
// which with SkeletonLines sizes the skeleton it shows until then. Both are 0
// for a body that is not rows: a document, a rendered file, or a file with
// none. Those keep the skeleton's default height.
func (f fileView) SkeletonHunks() int {
	hunks, _ := f.skeleton()
	return hunks
}

// SkeletonLines is how many lines a deferred card's body will hold.
func (f fileView) SkeletonLines() int {
	_, lines := f.skeleton()
	return lines
}

func (f fileView) skeleton() (hunks, lines int) {
	if f.IsDocument || f.Rendered != nil || f.Deleted {
		return 0, 0
	}
	for _, r := range f.Diff.Rows {
		if r.Header != "" {
			hunks++
		} else {
			lines++
		}
	}
	return hunks, lines
}

// threadView is the row under a line holding its comments, and the composer
// while one is open there.
type threadView struct {
	// ID is the row's element id, which a line comment's answer replaces.
	ID string
	// Cards are the line's comments.
	Cards []cardView
}

// commentView is one comment card.
type commentView struct {
	// ID is the comment's id.
	ID int64
	// Where is what the comment is attached to.
	Where string
	// Quoted is the text it points at, empty where it points at none.
	Quoted string
	// Body is what the reviewer wrote, or the agent's reply in a list of
	// replies.
	Body string
	// HTML is Body rendered from its Markdown.
	HTML string
	// Late says it was written after the verdict.
	Late bool
}

// roundPage reads the round an address names: the review's latest when the
// address has no round. It reports false for a review or a round that does not
// exist.
func (s *Server) roundPage(r *http.Request) (store.Review, reviewPage, bool, error) {
	return s.roundPageOf(r, "")
}

// roundPageOf is roundPage for one file's card. A path compares only that file
// and builds only its card, with the comments placed as the whole round places
// them. A path the round does not show leaves the page with no card. An empty
// path builds every card.
func (s *Server) roundPageOf(r *http.Request, only string) (store.Review, reviewPage, bool, error) {
	id, err := strconv.ParseInt(r.PathValue("review"), 10, 64)
	if err != nil {
		return store.Review{}, reviewPage{}, false, nil
	}
	review, err := s.db.s.Review(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		return store.Review{}, reviewPage{}, false, nil
	}
	if err != nil {
		return store.Review{}, reviewPage{}, false, err
	}
	number := review.LatestRound
	if given := r.PathValue("round"); given != "" {
		if number, err = strconv.Atoi(given); err != nil {
			return store.Review{}, reviewPage{}, false, nil
		}
	}
	// A round the review does not have is the store's not-found, from the
	// round's own read.
	view, err := s.roundView(r.Context(), review, number, r.URL.Query().Get("against") == "base", only)
	if errors.Is(err, store.ErrNotFound) {
		return store.Review{}, reviewPage{}, false, nil
	}
	return review, view, err == nil, err
}

// roundAnswer is what a review's round address answers. The latest round is the
// review's page, under either address.
func (s *Server) roundAnswer(r *http.Request) (pageAnswer, error) {
	review, view, ok, err := s.roundPage(r)
	if err != nil || !ok {
		return notFound(nil), err
	}
	if view.Round < review.LatestRound {
		return pageAnswer{page: page{Title: fmt.Sprintf("Round %d", view.Round), Back: "/reviews/" + strconv.FormatInt(review.ID, 10), BackLabel: "Review", Body: view}}, nil
	}
	return pageAnswer{page: page{Title: review.Title, Back: "/", BackLabel: "Queue", Body: view}}, nil
}

// roundView reads one round of a review and everything its page prints.
func (s *Server) roundView(ctx context.Context, review store.Review, number int, wholeReview bool, only string) (reviewPage, error) {
	project, err := s.db.s.Project(ctx, review.ProjectID)
	if err != nil {
		return reviewPage{}, err
	}
	round, err := s.db.s.Round(ctx, review.ID, number)
	if err != nil {
		return reviewPage{}, err
	}
	now := s.now()
	view := reviewPage{
		ID:          review.ID,
		Title:       review.Title,
		Project:     project.Name,
		ProjectHref: projectHref(project.ID),
		Agent:       review.Agent,
		Round:       round.Number,
		Abandoned:   review.State == store.StateAbandoned,
		Note:        noteHTML(review.ID, round.Number, round.Number == review.LatestRound, round.Note),
		Waiting:     render.Age(now, round.Created),
	}

	decision, err := s.db.s.Decision(ctx, round.ID)
	decided := err == nil
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return reviewPage{}, err
	}
	// A base git can no longer read, a lost repository or a missing root,
	// leaves nothing to compare against. The round's capture still holds every
	// file the agent changed, so the page shows those as captured and the
	// review can still be read and decided.
	root, err := s.copyRoot(ctx, round)
	if err != nil {
		return reviewPage{}, err
	}
	st, err := capture.Inspect(ctx, root, round.BaseCommit, project.InsideCheckout)
	if err != nil {
		return reviewPage{}, err
	}
	var cmp comparison
	if st.Measurable() {
		if cmp, err = s.compare(ctx, root, review, round, wholeReview, only); err != nil {
			return reviewPage{}, err
		}
	} else if err := s.captured(ctx, &view, st, review, round, only); err != nil {
		return reviewPage{}, err
	}
	moved, before, after := cmp.moved, cmp.before, cmp.after
	comments, err := s.db.s.Comments(ctx, round.ID)
	if err != nil {
		return reviewPage{}, err
	}

	if round.Number > 1 && only == "" {
		if view.Answered, err = s.answered(ctx, review, round); err != nil {
			return reviewPage{}, err
		}
	}

	if round.Number > 1 {
		view.Against = &againstControl{Previous: fmt.Sprintf("Since round %d", round.Number-1), Base: wholeReview}
	}
	current := round.Number == review.LatestRound
	against := url.Values{}
	if wholeReview {
		against.Set("against", "base")
	}
	view.AllFiles = withQuery(roundHref(review.ID, round.Number, current)+"/files/", against)
	if current {
		if view.Earlier, err = s.earlierRounds(ctx, review, now); err != nil {
			return reviewPage{}, err
		}
	}

	open := current && !decided && review.State == store.StateOpen
	var decisionAt *store.Decision
	if decided {
		decisionAt = &decision
	}
	acting := current && review.State != store.StateAbandoned
	// A passage's comments are written under its block, where the page shows
	// them, and are not listed again elsewhere.
	placed := map[int64]bool{}
	passages := map[string]map[[2]int][]store.Comment{}
	if acting {
		for _, c := range comments {
			if c.Level == store.LevelPassage {
				if passages[c.Path] == nil {
					passages[c.Path] = map[[2]int][]store.Comment{}
				}
				key := [2]int{c.StartLine, c.EndLine}
				passages[c.Path][key] = append(passages[c.Path][key], c)
			}
		}
	}
	stored, err := s.db.s.RoundFiles(ctx, round.ID)
	if err != nil {
		return reviewPage{}, err
	}
	views := make(map[string]string, len(stored))
	for _, f := range stored {
		views[f.Path] = f.View
	}
	files, added, removed := 0, 0, 0
	byPath := map[string]int{}
	// lastOld is the old side of the last document shown, which decides the
	// fresh layout when it is the only file.
	var lastOld []byte
	for _, m := range moved {
		if !store.Covers(review.Paths, m.Path) {
			continue
		}
		files++
		added += m.Result.Added
		removed += m.Result.Removed
		byPath[m.Path] = len(view.Shown)
		at := fileAt{review: review, round: round, current: current, wholeReview: wholeReview, path: m.Path, file: kind.ByName(m.Path)}
		file := fileView{
			Path:    m.Path,
			Added:   thousands(m.Result.Added),
			Removed: thousands(m.Result.Removed),
			Whole:   at.href(m.Path),
		}
		if moved := m.Result.Added + m.Result.Removed; moved > maxCardLines {
			file.Held, file.HeldHint = thousands(moved), heldHint
		}
		// The result's flags cover the line limit as well as the byte limit,
		// and a document past either shows the too-large line. Each block
		// starts a line of its own, so that is also what keeps the block
		// comparison under its own limit, past which a document would show
		// with nothing marked.
		at.stored = views[m.Path]
		if file.Mode, err = modeLine(ctx, before, after, m.Path); err != nil {
			return reviewPage{}, err
		}
		rendered, err := s.cardRendering(ctx, at, before, after, m)
		if err != nil {
			return reviewPage{}, err
		}
		if rendered != nil {
			file.Rendered = rendered
			// A page in its frame keeps the counts its source moved by. A file
			// shown as itself moved by no lines.
			file.Unmeasured = rendered.Frame == "" || !rendered.Sandboxed
			view.Shown = append(view.Shown, file)
			continue
		}
		if !at.markdown() || m.Result.Binary || m.Result.TooLarge {
			file.Diff = render.Diff(m.Path, m.Result)
			view.Shown = append(view.Shown, file)
			continue
		}
		old, _, err := before.Side(ctx, m.Path)
		if err != nil {
			return reviewPage{}, err
		}
		content, _, err := after.Side(ctx, m.Path)
		if err != nil {
			return reviewPage{}, err
		}
		// Two documents on one page could repeat a heading id, so a card
		// writes none, and a fragment link goes to the document's own page.
		// A card shows what changed and folds the rest. The fresh layout
		// shows this same rendering, which folds nothing, since a document
		// is fresh only where its old side has no passages to compare.
		doc := at.page()
		doc.HeadingIDs = false
		doc.Fold = true
		if byRange := passages[m.Path]; byRange != nil {
			doc.Commented = make(map[[2]int]struct{}, len(byRange))
			file.PassageCards = make(map[[2]int][]cardView, len(byRange))
			for key, comments := range byRange {
				doc.Commented[key] = struct{}{}
				for _, c := range comments {
					file.PassageCards[key] = append(file.PassageCards[key], cardOf(review.ID, round.Number, current, c, open, decisionAt))
				}
			}
		}
		file.IsDocument = true
		file.Parts = render.Document(old, content, doc)
		// A comment is placed once its passage is drawn, and a comment whose
		// range is no passage of the document is listed with the others.
		for _, part := range file.Parts {
			for _, p := range append([]render.Passage{part.Passage}, part.Fold...) {
				for _, c := range passages[m.Path][[2]int{p.First, p.Last}] {
					placed[c.ID] = true
				}
			}
		}
		file.RawDiff = at.viewHref("source")
		lastOld = old
		view.Shown = append(view.Shown, file)
	}
	deferred := files > maxSentFiles || added+removed > maxSentLines
	for i := range view.Shown {
		href := fmt.Sprintf("/api/reviews/%d/rounds/%d/cards/%s", review.ID, round.Number, escapePath(view.Shown[i].Path))
		view.Shown[i].BodyHref = withQuery(href, against)
		view.Shown[i].Deferred = deferred && view.Shown[i].Held == ""
	}
	if view.Unmeasurable == "" {
		view.Files = count(files, "file", "files")
		view.Added, view.Removed = thousands(added), thousands(removed)
	}
	// One new document on its own reads as a document, with nothing marked
	// and no card around it: marking every passage marks none.
	// The count of files the round shows, not the cards built: a card built
	// alone is always the only one, and would read as a fresh document in a
	// round of many.
	if cmp.shown == 1 && len(view.Shown) == 1 && view.Shown[0].IsDocument && !render.HasBlocks(lastOld) {
		view.Fresh = &view.Shown[0]
		// The document is the whole screen, and no card around it asks for its
		// body as it nears or offers to load it, so a deferred or held body
		// would never arrive. Nothing is saved by waiting for it: the review is
		// that one document. A very large one loads whole.
		view.Shown[0].Deferred = false
		view.Shown[0].Held, view.Shown[0].HeldHint = "", ""
	}
	view.Listed = len(view.Shown) > maxUnlistedFiles

	if acting {
		view.Acting = s.acting(review, round, open, against.Get("against"))
		for i := range view.Shown {
			p := view.Shown[i].Path
			view.Shown[i].List = &listView{ID: listID(store.LevelFile, p)}
			view.Shown[i].Threads = map[int]*threadView{}
			view.Shown[i].RemovedThreads = map[int]*threadView{}
			view.Shown[i].Slot = slotID(p)
		}
	}

	batched := 0
	for _, c := range comments {
		// A reply is listed with its round's replies even where the comment is
		// drawn at its passage. A reply written after the verdict is read on
		// the current round before the next one is asked for.
		if c.Reply != "" && placed[c.ID] {
			view.Replies = append(view.Replies, commentView{
				ID:    c.ID,
				Where: where(c, round.Number),
				Body:  c.Reply,
				HTML:  commentHTML(review.ID, round.Number, current, c.Path, c.Reply),
			})
		}
		if placed[c.ID] {
			if decided && c.Created.After(decision.Decided) {
				continue
			}
			batched++
			continue
		}
		late := decided && c.Created.After(decision.Decided)
		if !late {
			batched++
		}
		card := commentView{
			ID:     c.ID,
			Where:  where(c, round.Number),
			Quoted: dedent(c.Quoted),
			Body:   c.Body,
			HTML:   commentHTML(review.ID, round.Number, current, c.Path, c.Body),
			Late:   late,
		}
		if c.Reply != "" {
			view.Replies = append(view.Replies, commentView{
				ID:    c.ID,
				Where: card.Where,
				Body:  c.Reply,
				HTML:  commentHTML(review.ID, round.Number, current, c.Path, c.Reply),
			})
		}
		// The fresh layout has no card to hold a file's comments, so they
		// join the review's own.
		if i, ok := byPath[c.Path]; ok && current && view.Fresh == nil {
			file := &view.Shown[i]
			file.Comments = append(file.Comments, card)
			if file.List == nil {
				continue
			}
			// A line comment sits under its line when the diff shows that
			// line, and with the file's own comments otherwise.
			if c.Level == store.LevelLine && shows(file.Diff, c.StartLine) {
				t := file.Threads[c.StartLine]
				if t == nil {
					t = &threadView{ID: threadID(c.Path, c.StartLine)}
					file.Threads[c.StartLine] = t
				}
				t.Cards = append(t.Cards, cardOf(review.ID, round.Number, current, c, open, decisionAt))
				continue
			}
			if underRemovedRow(c, round.Number, wholeReview, file.Diff) {
				t := file.RemovedThreads[c.OldLine]
				if t == nil {
					t = &threadView{ID: removedThreadID(c.Path, c.OldLine)}
					file.RemovedThreads[c.OldLine] = t
				}
				t.Cards = append(t.Cards, cardOf(review.ID, round.Number, current, c, open, decisionAt))
				continue
			}
			file.List.Cards = append(file.List.Cards, cardOf(review.ID, round.Number, current, c, open, decisionAt))
			continue
		}
		if view.Acting != nil && c.Level == store.LevelReview {
			view.Acting.List.Cards = append(view.Acting.List.Cards, cardOf(review.ID, round.Number, current, c, open, decisionAt))
			continue
		}
		view.Comments = append(view.Comments, card)
	}

	if view.Acting != nil && view.Acting.Bar != nil {
		view.Acting.Bar.Count = len(comments)
	}
	view.Stream = fmt.Sprintf("/events?review=%d", review.ID)
	view.Place = fmt.Sprintf("%d:%d:%s", review.ID, round.Number, against.Get("against"))
	if view.Stamp, err = s.reviewStamp(ctx, review.ID); err != nil {
		return reviewPage{}, err
	}
	if decided {
		went := "The verdict went out " + render.Ago(now, decision.Decided) + "."
		if batched > 0 {
			went = count(batched, "comment", "comments") + " and the verdict went out " + render.Ago(now, decision.Decided) + "."
		}
		view.Decided = &decidedView{
			Approved: decision.Verdict == store.VerdictApprove,
			Pill:     verdictText(decision.Verdict) + " " + render.AgeAgo(now, decision.Decided),
			Sentence: went,
			Note:     noteHTML(review.ID, round.Number, current, decision.Note),
		}
		if !current {
			view.Decided.Pill = verdictText(decision.Verdict)
			view.Closed = fmt.Sprintf("Closed %s. Round %d is the current one.", render.Ago(now, decision.Decided), review.LatestRound)
		}
	}
	return view, nil
}

// answered reads the comments of the round before this one that have a reply.
// The reviewer's comment resolves its links against the round it was written
// on, since it pointed at what the reviewer saw. The reply resolves against the
// round this page shows, since it says what the work is now.
func (s *Server) answered(ctx context.Context, review store.Review, round store.Round) (*answeredView, error) {
	previous, err := s.db.s.Round(ctx, review.ID, round.Number-1)
	if err != nil {
		return nil, err
	}
	comments, err := s.db.s.Comments(ctx, previous.ID)
	if err != nil {
		return nil, err
	}
	current := round.Number == review.LatestRound
	out := &answeredView{Round: previous.Number}
	for _, c := range comments {
		if c.Reply == "" {
			continue
		}
		out.Items = append(out.Items, answeredItem{
			Comment: commentView{
				ID:     c.ID,
				Where:  where(c, previous.Number),
				Quoted: dedent(c.Quoted),
				Body:   c.Body,
				HTML:   commentHTML(review.ID, previous.Number, false, c.Path, c.Body),
			},
			Reply: commentView{
				Body: c.Reply,
				HTML: commentHTML(review.ID, round.Number, current, c.Path, c.Reply),
			},
		})
	}
	if len(out.Items) == 0 {
		return nil, nil
	}
	return out, nil
}

// earlierRounds lists every round before a review's latest, newest first.
func (s *Server) earlierRounds(ctx context.Context, review store.Review, now time.Time) ([]earlierRound, error) {
	var out []earlierRound
	for n := review.LatestRound - 1; n >= 1; n-- {
		round, err := s.db.s.Round(ctx, review.ID, n)
		if err != nil {
			return nil, err
		}
		row := earlierRound{Href: fmt.Sprintf("/reviews/%d/rounds/%d", review.ID, n), Label: fmt.Sprintf("Round %d", n)}
		decision, err := s.db.s.Decision(ctx, round.ID)
		switch {
		case err == nil:
			row.Label += " \u00b7 " + strings.ToLower(verdictText(decision.Verdict))
			row.Age = render.AgeAgo(now, decision.Decided)
		case !errors.Is(err, store.ErrNotFound):
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

// verdictText is a verdict as the page names it.
func verdictText(v store.Verdict) string {
	if v == store.VerdictApprove {
		return "Approved"
	}
	return "Changes requested"
}

// comparison is what a round's comparison found.
type comparison struct {
	// moved is each path compared, in path order.
	moved []capture.Moved
	// before and after are the two readers, so a document reads its sides
	// through the object ids the comparison already loaded in one batch.
	before, after *capture.Reader
	// shown is how many in-scope files the round moved, whether or not each was
	// compared.
	shown int
}

// compare diffs a round against the previous one, or against its base for the
// whole review and on a first round. It is the comparison the round's stored
// size was summed from, so the page's totals and the queue's agree.
//
// A path compares only that file. Which files moved is read from the captures'
// digests, so it costs no diff, and a path that did not move compares nothing.
func (s *Server) compare(ctx context.Context, root string, review store.Review, round store.Round, wholeReview bool, only string) (comparison, error) {
	current, err := s.roundFiles(ctx, round.ID)
	if err != nil {
		return comparison{}, err
	}
	var previous []store.File
	if round.Number > 1 && !wholeReview {
		before, err := s.db.s.Round(ctx, review.ID, round.Number-1)
		if err != nil {
			return comparison{}, err
		}
		if previous, err = s.roundFiles(ctx, before.ID); err != nil {
			return comparison{}, err
		}
	}
	before := capture.NewReader(root, round.BaseCommit, s.blobs, previous)
	now := capture.NewReader(root, round.BaseCommit, s.blobs, current)
	paths := capture.MovedPaths(before, now)
	cmp := comparison{before: before, after: now}
	for _, p := range paths {
		if store.Covers(review.Paths, p) {
			cmp.shown++
		}
	}
	if only != "" {
		if !store.Covers(review.Paths, only) || !slices.Contains(paths, only) {
			return cmp, nil
		}
		paths = []string{only}
	}
	cmp.moved, err = capture.ComparePaths(ctx, before, now, paths)
	return cmp, err
}

// cardRendering is a changed file's card shown as itself, a page in its
// frame where the agent chose that view, or the line naming a file with no
// rendering, and nil for a card of rows or a document. The card's default is
// the agent's choice or the file's own, since a card has no address to ask
// for another.
func (s *Server) cardRendering(ctx context.Context, at fileAt, before, after *capture.Reader, m capture.Moved) (*rendering, error) {
	switch {
	case at.file.Shown() || at.rendering() == kind.ViewImage:
		return s.renderShown(ctx, at, sideReader{reader: before, number: at.previousNumber()}, sideReader{reader: after, number: at.round.Number}, true)
	case at.rendering() == kind.ViewPage:
		return s.framePage(ctx, at, after)
	case at.file.Kind == kind.Other || m.Result.Binary:
		return nameBinary(ctx, at, after)
	}
	return nil, nil
}

// roundFiles is a round's capture as the reader takes it.
func (s *Server) roundFiles(ctx context.Context, roundID int64) ([]store.File, error) {
	stored, err := s.db.s.RoundFiles(ctx, roundID)
	if err != nil {
		return nil, err
	}
	out := make([]store.File, len(stored))
	for i, f := range stored {
		out[i] = f.File
	}
	return out, nil
}

// where is what a comment card names as its anchor. round is the number of the
// round the comment was written on, which names the file a removed line is
// numbered in.
func where(c store.Comment, round int) string {
	switch {
	case c.Level == store.LevelReview:
		return "This review"
	case c.OldLine > 0:
		return c.Path + ", " + api.RemovedLine(c.OldLine, c.OldBase, round)
	case c.StartLine > 0 && c.EndLine > c.StartLine:
		return fmt.Sprintf("%s:%d–%d", c.Path, c.StartLine, c.EndLine)
	case c.StartLine > 0:
		return fmt.Sprintf("%s:%d", c.Path, c.StartLine)
	default:
		return c.Path
	}
}

// paragraphs splits text at blank lines, the way a note is written.
func paragraphs(text string) []string {
	var out []string
	for _, p := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// thousands writes n with a comma between each group of three digits, as the
// tearouts write a large count.
func thousands(n int) string {
	digits := strconv.Itoa(n)
	if n < 0 {
		return "-" + thousands(-n)
	}
	var b strings.Builder
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(d)
	}
	return b.String()
}

// acting is what the current round offers the reviewer.
func (s *Server) acting(review store.Review, round store.Round, open bool, against string) *actingView {
	a := &actingView{Review: review.ID, Round: round.Number, State: "late", Against: against}
	a.List = listView{ID: listID(store.LevelReview, "")}
	if open {
		a.State = "open"
		a.Bar = &barView{Action: decisionHref(review.ID)}
	}
	return a
}

// captured fills a page whose round cannot be compared with the files the
// review changes, each as the round captured it, with no counts.
func (s *Server) captured(ctx context.Context, view *reviewPage, st capture.State, review store.Review, round store.Round, only string) error {
	stored, err := s.db.s.RoundFiles(ctx, round.ID)
	if err != nil {
		return err
	}
	files := make([]store.File, len(stored))
	for i, f := range stored {
		files[i] = f.File
	}
	reader := st.Reader(s.blobs, files)
	view.Unmeasurable = unmeasurable(st)
	shown := 0
	for _, f := range stored {
		if !f.InScope {
			continue
		}
		shown++
		if only != "" && f.Path != only {
			continue
		}
		at := fileAt{review: review, round: round, current: round.Number == review.LatestRound, path: f.Path, file: kind.ByName(f.Path)}
		file := fileView{Path: f.Path, Whole: at.href(f.Path), Unmeasured: true}
		if f.Digest == "" {
			file.Deleted = true
		} else {
			content, tooLarge, err := reader.Side(ctx, f.Path)
			if err != nil {
				return err
			}
			file.Diff = render.Plain(f.Path, content)
			file.Diff.TooLarge = file.Diff.TooLarge || tooLarge
		}
		view.Shown = append(view.Shown, file)
	}
	view.Files = count(shown, "file", "files")
	return nil
}

// underRemovedRow says whether a comment is drawn under a removed row of the
// diff the page shows: it was made on a removed row against the same
// comparison as the page's, and the diff has a removed row with that number.
// A first round has no previous round, so it is always read against the base.
// A number from the other comparison is not mapped, since that would need a
// second diff for each card, and the comment stays among the file's own with
// its label.
func underRemovedRow(c store.Comment, round int, wholeReview bool, f render.File) bool {
	if c.Level != store.LevelFile {
		return false
	}
	if c.OldBase != (wholeReview || round == 1) {
		return false
	}
	for _, r := range f.Rows {
		if r.Header == "" && r.Class == "del" && r.Number == c.OldLine {
			return true
		}
	}
	return false
}

// shows says whether a file's diff has a row for a line of the new side.
func shows(f render.File, line int) bool {
	for _, r := range f.Rows {
		if r.Header == "" && r.Class != "del" && r.Number == line {
			return true
		}
	}
	return false
}

// copyRoot is the root of the working copy a round was captured from, which is
// where everything the round reads live comes from.
func (s *Server) copyRoot(ctx context.Context, round store.Round) (string, error) {
	c, err := s.db.s.WorkingCopyByID(ctx, round.WorkingCopyID)
	return c.Root, err
}

// commentHTML renders a comment's Markdown for the round it is on. A relative
// link resolves against the directory of the file the comment is on, and
// against the project's root where it is on none, and goes to that file's page
// at the round.
func commentHTML(reviewID int64, number int, current bool, filePath, body string) string {
	return render.Comment(body, render.Page{
		Path: filePath,
		Href: func(p string) string {
			return fileHref(reviewID, number, current, p)
		},
	})
}

// noteHTML renders a round's note or verdict note, whose links resolve against
// the project's root.
func noteHTML(reviewID int64, number int, current bool, note string) string {
	return commentHTML(reviewID, number, current, "", note)
}
