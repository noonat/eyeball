import type { ReactNode } from "react";
import { useLocation, useNavigate } from "react-router";
import type { MouseEvent } from "react";
import type { Answered, Card, Comment, Review } from "../api/types";
import { AppLink } from "./AppLink";
import { CommentCard } from "./CommentCard";
import { CommentGroup, CommentItems } from "./CommentList";
import { Composer } from "./Composer";
import type { ComposerAt } from "./composerAt";
import { Counts } from "./Counts";
import { DecisionBar, type BarGuard } from "./DecisionBar";
import { DocumentBody, Markup } from "./DocumentBody";
import { Icon } from "./Icon";
import { Notice } from "./Notice";
import { Pill } from "./Pill";
import { CardDocument, ReviewCard } from "./ReviewCard";
import { ReviewUiContext, readOnly, type ReviewUi } from "./reviewUi";
import { Screen } from "./Screen";

interface ReviewScreenProps {
  /** The view of one round of a review. */
  readonly review: Review;
  /** The page's own state: the open composer, a comment being edited. */
  readonly ui?: Partial<ReviewUi> | undefined;
  /** What stands between the reader and a verdict. */
  readonly bar?:
    | (BarGuard & {
        held?: boolean;
        refused?: boolean;
        failure?: string;
      })
    | undefined;
  readonly onDecide?: ((verdict: "changes" | "approve") => void) | undefined;
  readonly offline?: boolean | undefined;
  readonly updateReady?: boolean | undefined;
  readonly onRetry?: (() => void) | undefined;
}

/**
 * One round of a review: the agent's note, who and what it is about, the
 * verdict if there is one, the comparison, a card for each file that moved,
 * the comments that belong to none, and for a round that can be commented on
 * the review's own composer and the decision bar.
 */
export function ReviewScreen({
  review,
  ui,
  bar,
  onDecide,
  ...notices
}: ReviewScreenProps) {
  const acting = review.acting;
  const state: ReviewUi = {
    ...readOnly,
    late: acting?.state === "late",
    ...ui,
  };
  const cards = review.cards ?? [];
  const fresh = review.fresh ? cards[0] : undefined;
  const reviewAt: ComposerAt = { level: "review" };
  // The bar steps aside while a comment is written, for the screen's height
  // with the keyboard up. Any open composer or edit form counts, empty or not,
  // and so does text in the review's own box, which is always open. The
  // verdict is held back while any of them holds text, so the hidden bar
  // removes nothing the reader could use.
  const writing =
    state.composer !== undefined ||
    (state.editing?.length ?? 0) > 0 ||
    (state.reviewText ?? "").trim() !== "";
  return (
    <ReviewUiContext.Provider value={state}>
      <Screen
        title={review.title}
        back={review.back}
        backLabel={review.back_label}
        waiting={review.waiting_count}
        {...notices}
        acting={acting?.state}
        footer={
          acting?.bar == null || writing ? null : (
            <DecisionBar
              count={acting.bar.count}
              onDecide={onDecide}
              {...bar}
            />
          )
        }
      >
        <Letter review={review} />
        <Brief review={review} />
        <Earlier review={review} />
        <Verdict review={review} />
        <AnsweredSection answered={review.answered} />
        {review.closed === "" ? null : <Discussion review={review} />}
        {review.decided === null || review.decided.note === "" ? null : (
          <VerdictNote note={review.decided.note} />
        )}
        {acting === null ? null : (
          <>
            <Composer
              at={reviewAt}
              id="comments-review"
              late={state.late}
              text={state.reviewText}
              onText={state.onReviewText}
              failure={state.failures?.["review"]}
              onSubmit={(text) => {
                state.onSubmit?.(reviewAt, text);
              }}
            />
            <CommentGroup
              id={acting.list_id}
              comments={acting.comments}
              at={reviewAt}
            />
          </>
        )}
        <Toolbar review={review} fresh={fresh} />
        {review.listed ? <FileList cards={cards} /> : null}
        {fresh !== undefined ? (
          fresh.body === null ? (
            <DocumentBody passages={[]} />
          ) : (
            <CardDocument card={fresh} body={fresh.body} />
          )
        ) : (
          cards.map((card) => <ReviewCard key={card.id} card={card} />)
        )}
        <div className="tree">
          <AppLink className="treerow" href={review.all_files}>
            <Icon name="folder" />
            <span className="nm">All files</span>
            <Icon name="chevron-right" />
          </AppLink>
        </div>
        {review.closed === "" ? <Discussion review={review} /> : null}
      </Screen>
    </ReviewUiContext.Provider>
  );
}

/** The agent's note, signed with the agent. */
function Letter({ review }: { readonly review: Review }) {
  return (
    <div className="note letter">
      <Markup html={review.note} />
      <span className="sig">
        <span className="agent">{review.agent}</span>
      </span>
    </div>
  );
}

/** What the review is: its state, its round, where it came from and its title. */
function Brief({ review }: { readonly review: Review }) {
  const decided = review.decided;
  return (
    <div className="brief">
      <div className="where">
        {review.abandoned ? (
          <Pill tone="plain">Abandoned</Pill>
        ) : decided !== null ? (
          <Pill tone={decided.approved ? "approved" : "changes"}>
            {decided.pill}
          </Pill>
        ) : (
          <Pill tone="waiting">Waiting {review.waiting}</Pill>
        )}
        <Pill tone="plain">Round {review.round}</Pill>
        <Pill tone="plain">#{review.id}</Pill>
        <span className="who">
          <AppLink className="bit" href={review.project_href}>
            <Icon name="folder" />
            <span className="project">{review.project}</span>
          </AppLink>
          <span className="bit">
            <Icon name="bot" />
            <span className="agent">{review.agent}</span>
          </span>
        </span>
      </div>
      <h2 className="title">{review.review_title}</h2>
    </div>
  );
}

/** The rounds before this one, each a link. */
function Earlier({ review }: { readonly review: Review }) {
  const earlier = review.earlier ?? [];
  if (earlier.length === 0) {
    return null;
  }
  return (
    <div className="section">
      <h2>
        Earlier rounds <span className="count">{earlier.length}</span>
      </h2>
      <div className="tree">
        {earlier.map((row) => (
          <AppLink key={row.href} className="treerow" href={row.href}>
            <Icon name="message-square" />
            <span className="nm">{row.label}</span>
            <span className="hint">{row.age}</span>
            <Icon name="chevron-right" />
          </AppLink>
        ))}
      </div>
    </div>
  );
}

/** What was decided, or that the round is closed, and why nothing is measured. */
function Verdict({ review }: { readonly review: Review }) {
  const decided = review.decided;
  return (
    <>
      {review.closed !== "" ? (
        <Notice tone="neutral">{review.closed}</Notice>
      ) : decided === null ? null : decided.approved ? (
        <Notice tone="neutral" icon="check">
          <strong>Approved.</strong> {decided.sentence}
        </Notice>
      ) : (
        <Notice tone="neutral" icon="message-square">
          <strong>Changes requested.</strong> {decided.sentence}
        </Notice>
      )}
      {review.unmeasurable === "" ? null : (
        <Notice tone="warn">
          {review.unmeasurable} Each file is shown as this round captured it.
        </Notice>
      )}
    </>
  );
}

/**
 * The comments of the round before this one that the agent answered, each with
 * its reply under it. The cards are read-only: their round is released, so they
 * have no Edit, Delete or address, and nothing here opens a composer. The reader
 * answers a reply by commenting on this round. An item is keyed by the comment's
 * id, since a reply has none.
 */
function AnsweredSection({ answered }: { readonly answered: Answered | null }) {
  const items = answered?.items ?? [];
  if (answered === null || items.length === 0) {
    return null;
  }
  return (
    <div className="section answered">
      <h2>
        Answered from round {answered.round}{" "}
        <span className="count">{items.length}</span>
      </h2>
      <div>
        {items.map((item) => (
          <div key={item.comment.id} className="answered-item">
            <CommentCard comment={item.comment} />
            <div className="note reply">
              <span className="from">The agent&rsquo;s reply</span>
              {item.reply.html === "" ? (
                <p>{item.reply.body}</p>
              ) : (
                <Markup html={item.reply.html} />
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

/** The note that went out with the verdict. */
function VerdictNote({ note }: { readonly note: string }) {
  return (
    <div className="note">
      <span className="from">Verdict note</span>
      <Markup html={note} />
    </div>
  );
}

/** The comments that belong to no card, and what was done about them. */
function Discussion({ review }: { readonly review: Review }) {
  return (
    <>
      <Section title="Comments" comments={review.comments} />
      <Section title="What was done" comments={review.replies} />
    </>
  );
}

interface SectionProps {
  readonly title: string;
  readonly comments: readonly Comment[] | null;
}

function Section({ title, comments }: SectionProps): ReactNode {
  if (comments === null || comments.length === 0) {
    return null;
  }
  return (
    <div className="section">
      <h2>
        {title} <span className="count">{comments.length}</span>
      </h2>
      <div>
        <CommentItems comments={comments} />
      </div>
    </div>
  );
}

interface ToolbarProps {
  readonly review: Review;
  readonly fresh: Card | undefined;
}

/** The totals, and the control choosing what the change is measured against. */
function Toolbar({ review, fresh }: ToolbarProps) {
  return (
    <div className="toolbar">
      {fresh !== undefined ? (
        <>
          <span className="counts">
            <b className="files">1 file, new</b>
          </span>
          <a className="btn small" href={fresh.raw_diff}>
            Raw diff
          </a>
        </>
      ) : review.unmeasurable !== "" ? (
        <span className="counts">
          <b className="files">{review.files}</b>
        </span>
      ) : (
        <span className="counts">
          <b className="files">{review.files}</b>&nbsp;
          <span className="plus">+{review.added}</span>{" "}
          <span className="minus">&minus;{review.removed}</span>
        </span>
      )}
      {review.against === null ? null : (
        <span className="segmented">
          <CompareLink against="previous" current={!review.against.base}>
            {review.against.previous}
          </CompareLink>
          <CompareLink against="base" current={review.against.base}>
            Whole review
          </CompareLink>
        </span>
      )}
    </div>
  );
}

interface CompareLinkProps {
  readonly against: "previous" | "base";
  readonly current: boolean;
  readonly children: string;
}

/**
 * One setting of the comparison. The link keeps the query alone as its address,
 * which the browser resolves against the page it is on, and a plain click moves
 * the router to the same address, so the round is fetched and drawn with no
 * page load.
 */
function CompareLink({ against, current, children }: CompareLinkProps) {
  const navigate = useNavigate();
  const search = `?against=${against}`;
  return (
    <a
      href={search}
      aria-current={current ? true : undefined}
      onClick={(event) => {
        if (!plainClick(event)) {
          return;
        }
        event.preventDefault();
        void navigate({ search });
      }}
    >
      {children}
    </a>
  );
}

/** Whether a click is the plain one that follows a link in place. */
function plainClick(event: MouseEvent): boolean {
  return (
    event.button === 0 &&
    !event.metaKey &&
    !event.ctrlKey &&
    !event.shiftKey &&
    !event.altKey
  );
}

/**
 * A list of the files, each a link to its card, for a round past ten. A plain
 * `#` anchor pushes a history entry the router files under the key of the
 * first page the app loaded, and its scroll then restores that page's place,
 * which is the queue's after a move from a scrolled queue. The link keeps the
 * hash as its address and moves the router to it, which scrolls to the card as
 * it does to any hash. The query stays, since a comparison is part of the
 * address.
 */
function FileList({ cards }: { readonly cards: readonly Card[] }) {
  const navigate = useNavigate();
  const { search } = useLocation();
  return (
    <nav className="tree filelist" aria-label="Files">
      {cards.map((card) => (
        <a
          key={card.id}
          className="treerow"
          href={`#${card.id}`}
          onClick={(event) => {
            if (!plainClick(event)) {
              return;
            }
            event.preventDefault();
            void navigate({ search, hash: `#${card.id}` });
          }}
        >
          <Icon name="file-text" />
          <span className="nm">
            <bdi>{card.path}</bdi>
          </span>
          {card.unmeasured ? null : (
            <Counts added={card.added} removed={card.removed} />
          )}
        </a>
      ))}
    </nav>
  );
}
