package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/cockroachdb/errors"

	"github.com/noonat/eyeball/internal/capture"
	"github.com/noonat/eyeball/internal/store"
)

// The sentences a write answers with. Each is shown beside the control that
// made the request, so it says what happened in the reviewer's terms.
const (
	failedWrite = "Eyeball could not do that. The daemon's log says why."
	noRound     = "That round is not part of this review."
	noComment   = "That comment is not part of this review."
	noReview    = "There is no such review."
	notThisForm = "This page could not have sent that. Reload it and try again."
	// oldVerdictPage is the sentence for a verdict that carries a note, which a
	// page loaded before verdicts lost their note sends.
	oldVerdictPage  = "This page is out of date: a verdict no longer takes a note. Reload it and try again."
	emptyComment    = "A comment needs some text."
	staleVerdict    = "This round was decided or withdrawn since the page loaded. The page reloads once nothing on it is unsaved."
	releasedComment = "This comment went out with the verdict, so it can no longer change."
	// emptyChangeRequest is the sentence beside a change request with no
	// comment. The bar draws its own wording for this state, so the sentence is
	// what a client that draws nothing of its own can show.
	emptyChangeRequest = "Requesting changes needs a comment. Add one on a line, a file or the review."
)

// cardView is one comment's card, with Edit and Delete while it can change.
type cardView struct {
	// ID is the comment's id, and the card's element id is built from it.
	ID int64
	// Href is the comment's own address, which Edit and Delete act on.
	Href string
	// Where, Quoted and Body are what the card shows, and HTML is Body
	// rendered from its Markdown.
	Where, Quoted, Body, HTML string
	// Late says it was written after its round's verdict, or on a round that
	// can no longer be decided, so it went out on its own.
	Late bool
	// Editable says its round has not been released, so it can change.
	Editable bool
}

// listView is the comments on one anchor: a file, or the review.
type listView struct {
	// ID is the list's element id.
	ID string
	// Cards are the comments, in the order the store reads them.
	Cards []cardView
}

// barView is the decision bar on an open current round.
type barView struct {
	// Action is the address the verdict posts to.
	Action string
	// Count is the comments on the round, shown above the buttons.
	Count int
}

// rejection is a write the server will not do, with the sentence saying why.
// The routes get one from the functions that check a write, so a refusal is the
// same wherever it is made.
type rejection struct {
	status int
	text   string
}

// commentInput is a comment as a route read it from its body.
type commentInput struct {
	level            store.Level
	path             string
	start, end, old  int
	againstBase      bool
	body, submission string
	// malformed says a field could not be read as a line number.
	malformed bool
}

// storeComment checks a comment and stores it on a round. The JSON route calls
// it once it has found the review and the round.
func (s *Server) storeComment(ctx context.Context, review store.Review, round store.Round, in commentInput) (store.Comment, *rejection, error) {
	if strings.TrimSpace(in.body) == "" {
		return store.Comment{}, &rejection{status: http.StatusBadRequest, text: emptyComment}, nil
	}
	nc, problem, err := s.newComment(ctx, review, round, in)
	if err != nil {
		return store.Comment{}, nil, err
	}
	if problem != "" {
		return store.Comment{}, &rejection{status: http.StatusBadRequest, text: problem}, nil
	}
	stored, err := s.db.AddComment(ctx, nc)
	return stored, nil, err
}

// newComment reads a comment into what the store takes. The quote is read
// from the round's frozen content, never taken from the page: a second copy of
// text the server holds would have nothing checking that the two agree. A
// non-empty problem is the sentence a comment that cannot be stored is refused
// with.
func (s *Server) newComment(ctx context.Context, review store.Review, round store.Round, in commentInput) (store.NewComment, string, error) {
	nc := store.NewComment{
		RoundID:    round.ID,
		Level:      in.level,
		Path:       in.path,
		Body:       in.body,
		Submission: in.submission,
	}
	if in.malformed {
		return nc, notThisForm, nil
	}
	level, path, start, end, old := in.level, in.path, in.start, in.end, in.old
	switch level {
	case store.LevelReview:
		if path != "" || start != 0 || end != 0 || old != 0 {
			return nc, notThisForm, nil
		}
		return nc, "", nil
	case store.LevelFile:
		if path == "" || start != 0 || end != 0 {
			return nc, notThisForm, nil
		}
		if old == 0 {
			return nc, "", nil
		}
		quoted, problem, err := s.quote(ctx, review, round, path, old, old, true, in.againstBase)
		nc.Quoted = quoted
		nc.OldLine = old
		// A first round has no previous round, so its removed rows are the
		// base's whatever the page sent.
		nc.OldBase = in.againstBase || round.Number == 1
		return nc, problem, err
	case store.LevelLine, store.LevelPassage:
		if end == 0 {
			end = start
		}
		if path == "" || start == 0 || end < start || old != 0 || level == store.LevelLine && end != start {
			return nc, notThisForm, nil
		}
		quoted, problem, err := s.quote(ctx, review, round, path, start, end, false, false)
		nc.StartLine, nc.EndLine, nc.Quoted = start, end, quoted
		return nc, problem, err
	default:
		return nc, notThisForm, nil
	}
}

// quote reads lines first to last of path as of round, or, for a removed row,
// from the side of the comparison it was removed from: the previous round, or
// the base for the whole review.
func (s *Server) quote(ctx context.Context, review store.Review, round store.Round, path string, first, last int, removed, wholeReview bool) (string, string, error) {
	clean, err := capture.CleanPath(path)
	if errors.Is(err, capture.ErrNotFound) {
		return "", notThisForm, nil
	}
	if err != nil {
		return "", "", err
	}
	project, err := s.db.s.Project(ctx, review.ProjectID)
	if err != nil {
		return "", "", err
	}
	root, err := s.copyRoot(ctx, round)
	if err != nil {
		return "", "", err
	}
	st, err := capture.Inspect(ctx, root, round.BaseCommit, project.InsideCheckout)
	if err != nil {
		return "", "", err
	}
	var files []store.File
	if removed {
		files, err = s.previousFiles(ctx, fileAt{review: review, round: round, wholeReview: wholeReview})
	} else {
		files, err = s.roundFiles(ctx, round.ID)
	}
	if err != nil {
		return "", "", err
	}
	content, tooLarge, err := st.Reader(s.blobs, files).Side(ctx, clean)
	if err != nil || tooLarge || content == nil {
		// A path the round cannot read is the client's mistake, since every
		// line the page offers is one it read.
		return "", fmt.Sprintf("Round %d holds no readable copy of %s.", round.Number, clean), nil
	}
	lines := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	if last > len(lines) {
		return "", fmt.Sprintf("%s has no line %d.", clean, last), nil
	}
	return strings.Join(lines[first-1:last], "\n"), "", nil
}

// changeComment replaces a comment's body. A comment that is gone is the
// store's not-found, which the caller already ruled out by resolving the id.
func (s *Server) changeComment(ctx context.Context, id int64, body string) (*rejection, error) {
	if id == 0 {
		return &rejection{status: http.StatusNotFound, text: noComment}, nil
	}
	if strings.TrimSpace(body) == "" {
		return &rejection{status: http.StatusBadRequest, text: emptyComment}, nil
	}
	err := s.db.EditComment(ctx, id, body)
	if errors.Is(err, store.ErrRoundClosed) {
		return &rejection{status: http.StatusConflict, text: releasedComment}, nil
	}
	return nil, err
}

// removeComment deletes a comment. An id of 0 is a comment already gone.
func (s *Server) removeComment(ctx context.Context, id int64) (*rejection, error) {
	if id == 0 {
		return nil, nil
	}
	err := s.db.DeleteComment(ctx, id)
	if errors.Is(err, store.ErrRoundClosed) {
		return &rejection{status: http.StatusConflict, text: releasedComment}, nil
	}
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	return nil, nil
}

// recordVerdict stores a verdict on a round. A change request with nothing in
// it is a 422, which the route answers with the sentence.
func (s *Server) recordVerdict(ctx context.Context, review store.Review, round store.Round, verdict store.Verdict) (*rejection, error) {
	if verdict != store.VerdictApprove && verdict != store.VerdictChanges {
		return &rejection{status: http.StatusBadRequest, text: notThisForm}, nil
	}
	if review.State != store.StateOpen || round.Number != review.LatestRound {
		return &rejection{status: http.StatusConflict, text: staleVerdict}, nil
	}
	// A verdict carries no note. The store still takes one for the notes it
	// holds from before, and a change request needs a comment on its own.
	err := s.db.Decide(ctx, round.ID, verdict, "")
	switch {
	case errors.Is(err, store.ErrEmptyChangeRequest):
		return &rejection{status: http.StatusUnprocessableEntity, text: emptyChangeRequest}, nil
	case errors.Is(err, store.ErrAlreadyDecided), errors.Is(err, store.ErrNotOpen):
		return &rejection{status: http.StatusConflict, text: staleVerdict}, nil
	}
	return nil, err
}

// writeReview resolves the review a write's address names. A review that does
// not exist is a 404 with a sentence the page can show.
func (s *Server) writeReview(w http.ResponseWriter, r *http.Request) (store.Review, bool, error) {
	id, err := strconv.ParseInt(r.PathValue("review"), 10, 64)
	if err != nil {
		refuseJSON(w, http.StatusNotFound, noReview)
		return store.Review{}, false, nil
	}
	review, err := s.db.s.Review(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		refuseJSON(w, http.StatusNotFound, noReview)
		return store.Review{}, false, nil
	}
	if err != nil {
		return store.Review{}, false, err
	}
	return review, true, nil
}

// findRound resolves a round by its number within its review.
func (s *Server) findRound(w http.ResponseWriter, r *http.Request, review store.Review, number int) (store.Round, bool, error) {
	round, err := s.db.s.Round(r.Context(), review.ID, number)
	if errors.Is(err, store.ErrNotFound) {
		refuseJSON(w, http.StatusNotFound, noRound)
		return store.Round{}, false, nil
	}
	if err != nil {
		return store.Round{}, false, err
	}
	return round, true, nil
}

// reviewComment resolves the comment an address names. A comment of another
// review is a 404, so one review's page cannot touch another's comment. A
// comment that no longer exists answers id 0 and leaves the caller to decide.
func (s *Server) reviewComment(w http.ResponseWriter, r *http.Request, review store.Review) (int64, bool, error) {
	id, err := strconv.ParseInt(r.PathValue("comment"), 10, 64)
	if err != nil {
		refuseJSON(w, http.StatusNotFound, noComment)
		return 0, false, nil
	}
	owner, err := s.db.CommentReview(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		return 0, true, nil
	}
	if err != nil {
		return 0, false, err
	}
	if owner != review.ID {
		refuseJSON(w, http.StatusNotFound, noComment)
		return 0, false, nil
	}
	return id, true, nil
}

// card reads one comment as its card.
func (s *Server) card(ctx context.Context, review store.Review, id int64) (cardView, error) {
	c, number, err := s.db.s.Comment(ctx, id)
	if err != nil {
		return cardView{}, err
	}
	round, err := s.db.s.Round(ctx, review.ID, number)
	if err != nil {
		return cardView{}, err
	}
	open, decided, err := s.roundOpen(ctx, review, round)
	if err != nil {
		return cardView{}, err
	}
	return cardOf(review.ID, number, number == review.LatestRound, c, open, decided), nil
}

// roundOpen says whether a round can still be decided, and when it was
// decided if it has been.
func (s *Server) roundOpen(ctx context.Context, review store.Review, round store.Round) (bool, *store.Decision, error) {
	d, err := s.db.Decision(ctx, round.ID)
	if errors.Is(err, store.ErrNotFound) {
		return review.State == store.StateOpen && round.Number == review.LatestRound, nil, nil
	}
	if err != nil {
		return false, nil, err
	}
	return false, &d, nil
}

// cardOf is a comment's card on a round that is open or not. A comment on a
// round that can no longer be decided went out on its own: after the verdict,
// or on a round withdrawn before one.
func cardOf(reviewID int64, number int, current bool, c store.Comment, open bool, decided *store.Decision) cardView {
	late := !open && (decided == nil || c.Created.After(decided.Decided))
	return cardView{
		ID:       c.ID,
		Href:     fmt.Sprintf("/api/reviews/%d/comments/%d", reviewID, c.ID),
		Where:    where(c, number),
		Quoted:   dedent(c.Quoted),
		Body:     c.Body,
		HTML:     commentHTML(reviewID, number, current, c.Path, c.Body),
		Late:     late,
		Editable: open,
	}
}

// tally counts the comments on the review's latest round.
func (s *Server) tally(ctx context.Context, review store.Review) (int, error) {
	round, err := s.db.s.Round(ctx, review.ID, review.LatestRound)
	if err != nil {
		return 0, err
	}
	comments, err := s.db.s.Comments(ctx, round.ID)
	if err != nil {
		return 0, err
	}
	return len(comments), nil
}

// listID is the element id of the comment list an anchor's comments go in: one
// per file, and one for the review. A path is hashed because it may hold
// characters an id selector cannot carry without escaping.
func listID(level store.Level, path string) string {
	if level == store.LevelReview || path == "" {
		return "comments-review"
	}
	return "comments-" + pathKey(path)
}

// pathKey is a short hash of a path for element ids, which a path may hold
// characters an id selector cannot carry without escaping.
func pathKey(path string) string {
	sum := sha256.Sum256([]byte(path))
	return hex.EncodeToString(sum[:6])
}

// threadID is the element id of the row under a line, hashed as listID is.
func threadID(path string, line int) string {
	return fmt.Sprintf("thread-%s-%d", pathKey(path), line)
}

// removedThreadID is the element id of the group under a removed row, which
// the app's composerId builds the same way.
func removedThreadID(path string, oldLine int) string {
	return fmt.Sprintf("thread-%s-o%d", pathKey(path), oldLine)
}

// passageID is the element id of the group under a passage.
func passageID(path string, first, last int) string {
	return fmt.Sprintf("thread-%s-p%d-%d", pathKey(path), first, last)
}

// slotID is the element id of a file's composer slot, hashed as listID is.
func slotID(path string) string {
	return "slot-" + pathKey(path)
}

func decisionHref(reviewID int64) string {
	return fmt.Sprintf("/api/reviews/%d/decision", reviewID)
}

// plain answers with one sentence of plain text, which the page's failure
// handler shows beside the control that sent the request.
func plain(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(text))
}

// dedent drops the indentation every line of a quote shares, so a quoted line
// of code reads from its first character rather than wrapping after its tabs.
// The stored quote keeps it, since the agent is given the text exactly.
func dedent(s string) string {
	lines := strings.Split(s, "\n")
	common := ""
	first := true
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			continue
		}
		lead := l[:len(l)-len(strings.TrimLeft(l, " \t"))]
		if first || !strings.HasPrefix(lead, common) {
			common = sharedPrefix(common, lead, first)
		}
		first = false
	}
	if common == "" {
		return s
	}
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(l, common)
	}
	return strings.Join(lines, "\n")
}

// sharedPrefix is the longest prefix of a and b, or b alone for the first
// line seen.
func sharedPrefix(a, b string, first bool) string {
	if first {
		return b
	}
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return a[:n]
}
