import { useLayoutEffect, useRef, type FormEvent } from "react";
import { bringIntoView } from "./bringIntoView";
import type { Comment } from "../api/types";
import { Failed } from "./CommentCard";
import { GrowField } from "./GrowField";
import { Icon } from "./Icon";

interface CommentEditProps {
  readonly comment: Comment;
  /**
   * What the field holds, when the page keeps it so a draft can. The field is
   * the comment's own text until then.
   */
  readonly text?: string | undefined;
  readonly onText?: ((text: string) => void) | undefined;
  /** The reader tapped Edit, so the form is brought into view and focused. */
  readonly bring?: boolean | undefined;
  /** Called after the form was brought into view. */
  readonly onBrought?: (() => void) | undefined;
  /** What the request to save it failed with. */
  readonly failure?: string | undefined;
  readonly onSave?: ((body: string) => void) | undefined;
  readonly onCancel?: (() => void) | undefined;
}

/** A comment's text in a field, in place of the comment, while it is edited. */
export function CommentEdit({
  comment,
  text,
  onText,
  bring,
  onBrought,
  failure,
  onSave,
  onCancel,
}: CommentEditProps) {
  const form = useRef<HTMLFormElement>(null);
  // The callback is the page's and changes on every render, and the form is
  // brought once, as the tap opens it.
  const brought = useRef(onBrought);
  useLayoutEffect(() => {
    brought.current = onBrought;
  });
  useLayoutEffect(() => {
    if (bring === true && form.current !== null) {
      bringIntoView(form.current, false);
      brought.current?.();
    }
  }, [bring]);
  const submit = (event: FormEvent<HTMLFormElement>): void => {
    event.preventDefault();
    const field = event.currentTarget.elements.namedItem("body");
    if (field instanceof HTMLTextAreaElement) {
      onSave?.(field.value);
    }
  };
  return (
    <form
      className="composer"
      id={`comment-${comment.id}`}
      ref={form}
      onSubmit={submit}
    >
      <div className="anchor">{comment.where}</div>
      <GrowField
        name="body"
        aria-label="Edit comment"
        {...(text === undefined
          ? { defaultValue: comment.body }
          : {
              value: text,
              onChange: (event) => {
                onText?.(event.currentTarget.value);
              },
            })}
      />
      <div className="foot">
        <span className="hint">Editing</span>
        <span className="acts">
          <button
            type="button"
            className="btn small ghost"
            onClick={() => {
              onCancel?.();
            }}
          >
            <Icon name="x" />
            Cancel
          </button>
          <button type="submit" className="btn small accent">
            Save
          </button>
        </span>
      </div>
      {failure === undefined ? null : <Failed text={failure} />}
    </form>
  );
}
