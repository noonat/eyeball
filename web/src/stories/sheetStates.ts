import type { ScreenState } from "./ScreenSheet";

// The states each screen sheet lays out, by story id. They are listed by hand,
// so ScreenCoverage.stories.tsx fails when a screen story is on none of them.

/** The states on the project sheet. */
export const projectStates: readonly ScreenState[] = [
  { id: "project-screen--populated", caption: "populated" },
  {
    id: "project-screen--worktrees",
    caption: "a main checkout and a worktree",
  },
  {
    id: "project-screen--worktree-committed",
    caption: "the worktree committed",
  },
  { id: "project-screen--clean", caption: "everything committed" },
  { id: "project-screen--not-git", caption: "not a git repository" },
  { id: "screen-arrival--loading", caption: "before the view arrives" },
  {
    id: "screen-arrival--not-found-plain",
    caption: "an address with nothing at it",
  },
  { id: "screen-arrival--not-found-refused", caption: "a live read refused" },
];

/** The states on the tree sheet. */
export const treeStates: readonly ScreenState[] = [
  { id: "tree-screen--root", caption: "the root" },
  { id: "tree-screen--subdirectory", caption: "a subdirectory" },
];

/** The states on the file sheet. */
export const fileStates: readonly ScreenState[] = [
  { id: "file-screen--whole", caption: "marked" },
  { id: "file-screen--plain", caption: "plain" },
  { id: "file-screen--document", caption: "a document" },
  { id: "file-screen--document-source", caption: "a document, as source" },
  { id: "file-screen--context", caption: "context, from the base" },
  { id: "file-screen--live", caption: "live, from disk" },
  { id: "file-screen--image-context", caption: "an unchanged image" },
  { id: "file-screen--mode", caption: "a mode change" },
  { id: "file-screen--worktree", caption: "a worktree&rsquo;s live file" },
];

/** The states on the media sheet. */
export const mediaStates: readonly ScreenState[] = [
  { id: "file-screen--page", caption: "a page" },
  { id: "file-screen--image-changed", caption: "a changed image" },
  { id: "file-screen--image-new", caption: "a new image" },
  { id: "file-screen--image-deleted", caption: "a deleted image" },
  { id: "file-screen--svg", caption: "an SVG, as an image" },
  { id: "file-screen--audio-changed", caption: "a changed recording" },
  { id: "file-screen--video-new", caption: "a new video" },
  { id: "file-screen--pdf", caption: "a PDF" },
  { id: "file-screen--too-large", caption: "past the send limit" },
  { id: "file-screen--binary", caption: "no rendering" },
];

/** The states on the sheet of a review's rounds. */
export const reviewStates: readonly ScreenState[] = [
  { id: "review-screen--round-two", caption: "a document, second round" },
  { id: "review-screen--whole-review", caption: "the whole review" },
  {
    id: "review-screen--round-one-closed",
    caption: "an earlier round, closed",
  },
  { id: "review-screen--answered", caption: "round 1 answered" },
  { id: "review-screen--code", caption: "code, waiting" },
  { id: "review-screen--approved", caption: "approved" },
  { id: "review-screen--fresh", caption: "a new document" },
  { id: "review-screen--earlier", caption: "reached from the current round" },
  { id: "review-screen--abandoned", caption: "withdrawn by the agent" },
  { id: "review-screen--unmeasurable", caption: "a base git cannot read" },
  {
    id: "review-screen--markdown",
    caption: "Markdown in the note, comments and replies",
  },
];

/** The states on the sheet of large rounds and what a card holds. */
export const largeReviewStates: readonly ScreenState[] = [
  { id: "review-screen--deferred", caption: "bodies on their way" },
  { id: "review-screen--held", caption: "a file held back" },
  { id: "review-screen--listed", caption: "twelve files, listed" },
  { id: "review-screen--rendered", caption: "files shown as themselves" },
  { id: "review-states--body-failed", caption: "a body that did not load" },
  {
    id: "review-states--load-failed",
    caption: "a held file that did not load",
  },
];

/** The states on the sheet of comments and composers. */
export const reviewCommentStates: readonly ScreenState[] = [
  {
    id: "review-states--quote-under-line",
    caption: "a line's comment, no quote",
  },
  {
    id: "review-states--quote-under-passage",
    caption: "a passage's comment, no quote",
  },
  {
    id: "review-states--quote-under-composer",
    caption: "a line's composer over its comment, no quote",
  },
  {
    id: "review-states--quote-under-passage-composer",
    caption: "a passage's composer over its comment, no quote",
  },
  {
    id: "review-states--quote-in-list-line",
    caption: "the line's comment in the file's list",
  },
  {
    id: "review-states--quote-in-list-passage",
    caption: "the passage's comment in the file's list",
  },
  {
    id: "review-states--quote-cut",
    caption: "a long quote, cut to three lines",
  },
  { id: "review-states--quote-opened", caption: "the long quote opened" },
  { id: "review-states--quote-short", caption: "a short quote, no button" },
  {
    id: "review-states--quote-rewrapped",
    caption: "a quote after a narrower box",
  },
  {
    id: "review-states--quote-after-font-swap",
    caption: "a quote pushed to four lines by a late font",
  },
  {
    id: "review-states--quote-in-answered",
    caption: "quotes in the answered section",
  },
  {
    id: "review-states--quote-at-foot",
    caption: "a quote at the file's foot",
  },
  {
    id: "review-states--quote-thread-pending",
    caption: "sending and unsent cards in a thread, no quote",
  },
  { id: "review-states--composer-on-line", caption: "a composer under a line" },
  {
    id: "review-states--composer-on-removed-line",
    caption: "a composer on a removed line",
  },
  {
    id: "review-states--removed-line-comment",
    caption: "a comment under a removed line, on a decided round",
  },
  {
    id: "review-states--composer-on-removed-line-commented",
    caption: "a composer above that comment",
  },
  {
    id: "review-states--removed-line-sending",
    caption: "a removed line's comment sending",
  },
  {
    id: "review-states--removed-line-unsent",
    caption: "a removed line's comment not saved",
  },
  {
    id: "review-states--removed-line-unplaced",
    caption: "a removed line's comment with no row to sit under",
  },
  {
    id: "review-states--removed-line-not-acting",
    caption: "a removed line on a round that takes no comments",
  },
  {
    id: "review-states--removed-line-at-foot",
    caption: "removed-line comments at the file's foot",
  },
  {
    id: "review-states--composer-on-passage",
    caption: "a composer under a passage",
  },
  { id: "review-states--composer-on-file", caption: "a composer on a file" },
  {
    id: "review-states--composer-on-decided-round",
    caption: "a composer on a decided round",
  },
  { id: "review-states--editing-a-comment", caption: "a comment being edited" },
  {
    id: "review-states--composer-grown",
    caption: "a composer holding forty lines",
  },
  {
    id: "review-states--edit-grown",
    caption: "an edit form holding forty lines",
  },
  {
    id: "review-states--edit-grown-from-body",
    caption: "an edit form opened on a comment of forty lines",
  },
  {
    id: "review-states--review-box-grown",
    caption: "the review box holding forty lines",
  },
  {
    id: "review-states--composer-short",
    caption: "a composer holding two lines",
  },
  { id: "review-states--review-box-typed", caption: "the review box typed in" },
  { id: "review-states--review-box-empty", caption: "the review box empty" },
  { id: "review-states--sending", caption: "a comment sending" },
  { id: "review-states--unsent", caption: "a comment not saved" },
  { id: "review-states--composer-failed", caption: "a comment refused" },
  { id: "review-states--edit-failed", caption: "a save that failed" },
  {
    id: "review-states--comment-actions-failed",
    caption: "a delete that failed",
  },
  { id: "review-states--unsent-failed", caption: "a retry that failed" },
];

/** The states on the sheet of the decision bar and the screen before its view. */
export const reviewBarStates: readonly ScreenState[] = [
  { id: "review-states--bar-at-rest", caption: "the count and the verdicts" },
  {
    id: "review-states--bar-refused",
    caption: "changes requested with no comment",
  },
  { id: "review-states--bar-offline", caption: "offline" },
  { id: "review-states--bar-failed", caption: "a verdict that failed" },
  { id: "review-states--loading", caption: "before the view arrives" },
];

/** The states on the sheet of failures answered to a page load. */
export const errorStates: readonly ScreenState[] = [
  { id: "screen-error--not-found", caption: "404, nothing at the address" },
  { id: "screen-error--not-allowed", caption: "405, a method not answered" },
  { id: "screen-error--too-large", caption: "413, past the send limit" },
  { id: "screen-error--failed", caption: "500, no count for the eye" },
];
