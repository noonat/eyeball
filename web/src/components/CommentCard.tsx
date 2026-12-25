import {
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type MouseEvent,
} from "react";
import type { Comment } from "../api/types";
import { Markup } from "./DocumentBody";
import { Icon } from "./Icon";

/**
 * Where a comment is in its trip to the server. A comment the reader just
 * sent is sending until the answer comes, and one the server could not take
 * stays unsent, with its text, until it is retried or deleted. A comment in
 * neither state has no mark.
 */
export type CommentState = "sending" | "unsent";

interface CommentCardProps {
  readonly comment: Comment;
  readonly state?: CommentState | undefined;
  /**
   * Whether the card is drawn directly under the line or passage it quotes,
   * where that text is on screen above it and the quote would repeat it. The
   * default keeps the quote, so a container that forgets the flag shows a
   * redundant quote and loses nothing.
   */
  readonly under?: boolean | undefined;
  /** What a request for one of its actions failed with, shown after them. */
  readonly failure?: string | undefined;
  readonly onEdit?: (() => void) | undefined;
  readonly onDelete?: (() => void) | undefined;
  readonly onRetry?: (() => void) | undefined;
}

/**
 * One comment: what it is attached to, the text it quotes, and what the
 * reviewer wrote. A comment of a round that can still change has Edit and
 * Delete. One written after the verdict says so. A comment a round lists with
 * no way to change it has no address of its own, and so no id.
 */
export function CommentCard({
  comment,
  state,
  under,
  failure,
  onEdit,
  onDelete,
  onRetry,
}: CommentCardProps) {
  const own = comment.href !== "";
  const id = own ? `comment-${comment.id}` : undefined;
  const className = state === "unsent" ? "comment unsent" : "comment";
  return (
    <div
      className={className}
      id={id}
      data-sending={state === "sending" ? "" : undefined}
    >
      <div className="anchor">
        <span className="where">{comment.where}</span>
        {comment.late ? <span>after the verdict</span> : null}
        {state === "sending" ? <span>Sending…</span> : null}
      </div>
      {comment.quoted === "" || under === true ? null : (
        <Quote key={comment.quoted} text={comment.quoted} />
      )}
      {comment.html === "" ? (
        <p>{comment.body}</p>
      ) : (
        <Markup html={comment.html} />
      )}
      {state === "unsent" ? (
        <div className="acts">
          <Action icon="refresh-cw" onAct={onRetry} button>
            Retry now
          </Action>
          <Action icon="trash-2" onAct={onDelete} button>
            Delete
          </Action>
        </div>
      ) : comment.editable && state === undefined ? (
        <div className="acts">
          <Action icon="pencil" onAct={onEdit} href={`#${id}`}>
            Edit
          </Action>
          <Action icon="trash-2" onAct={onDelete} href={`#${id}`}>
            Delete
          </Action>
        </div>
      ) : null}
      {failure === undefined ? null : <Failed text={failure} />}
    </div>
  );
}

/**
 * The text a comment quotes, cut to three lines. The cut is by height, since a
 * wrapped line is as long as the box is wide, and it is on an inner element so
 * that the blockquote's padding stays outside the clamp: a clamp on the
 * blockquote paints the top of line four in its padding. The button is drawn
 * only when the clamp hides something, measured while the quote is clamped and
 * again when the box is resized, since a turned phone rewraps the text. An
 * opened quote keeps its button, to close it, and is not measured because it
 * cannot overflow. The expansion is state of the card and is lost when the
 * card remounts. The caller keys it by the text, so new text is measured
 * afresh and starts closed.
 */
function Quote({ text }: { readonly text: string }) {
  const inner = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState(false);
  const [overflows, setOverflows] = useState(false);
  useLayoutEffect(() => {
    const element = inner.current;
    if (element === null || open) {
      return undefined;
    }
    const measure = (): void => {
      setOverflows(element.scrollHeight > element.clientHeight);
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    // The clamped box keeps its size when a font that loads late has wider
    // glyphs and pushes the text from three lines to four, so the box's own
    // resize does not see it. Measured with letter-spacing: `scrollHeight` 72
    // against `clientHeight` 54 and no callback.
    const fonts = document.fonts;
    let live = true;
    fonts.addEventListener("loadingdone", measure);
    void fonts.ready.then(() => {
      if (live) {
        measure();
      }
    });
    return () => {
      live = false;
      fonts.removeEventListener("loadingdone", measure);
      observer.disconnect();
    };
  }, [open]);
  return (
    <blockquote className={open ? "quoted open" : "quoted"}>
      <div className="text" ref={inner}>
        {text}
      </div>
      {open || overflows ? (
        <button
          type="button"
          className="more"
          aria-expanded={open}
          onClick={() => {
            setOpen(!open);
          }}
        >
          {open ? "Show less" : "Show more"}
        </button>
      ) : null}
    </blockquote>
  );
}

/**
 * The line a request that failed leaves beside the control that made it,
 * because that is where the reader is looking. It is an alert, so a screen
 * reader says it as it appears. A body that failed to load carries a link that
 * asks again, drawn at the end of the line as the template page drew it.
 */
export function Failed({
  text,
  onRetry,
}: {
  readonly text: string;
  readonly onRetry?: (() => void) | undefined;
}) {
  return (
    <span className="failed" role="alert">
      {text}
      {onRetry === undefined ? null : (
        <>
          {" "}
          <a
            className="retry"
            role="button"
            tabIndex={0}
            onClick={() => {
              onRetry();
            }}
            onKeyDown={(event) => {
              if (event.key === "Enter" || event.key === " ") {
                event.preventDefault();
                onRetry();
              }
            }}
          >
            Retry
          </a>
        </>
      )}
    </span>
  );
}

interface ActionProps {
  readonly icon: "refresh-cw" | "trash-2" | "pencil";
  readonly onAct: (() => void) | undefined;
  /** A link to the card itself, for an action that moves nothing. */
  readonly href?: string;
  /** An action with no address is a button by role, as an anchor can be. */
  readonly button?: boolean;
  readonly children: string;
}

/** One of a card's actions: a link to the card, or a button by role. */
function Action({ icon, onAct, href, button, children }: ActionProps) {
  const press = (event: MouseEvent): void => {
    event.preventDefault();
    onAct?.();
  };
  const key = (event: KeyboardEvent): void => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onAct?.();
    }
  };
  if (button === true) {
    return (
      <a role="button" tabIndex={0} onClick={press} onKeyDown={key}>
        <Icon name={icon} />
        {children}
      </a>
    );
  }
  return (
    <a href={href} onClick={press}>
      <Icon name={icon} />
      {children}
    </a>
  );
}
