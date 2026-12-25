import type { Comment } from "../api/types";
import { CommentCard } from "./CommentCard";
import { CommentEdit } from "./CommentEdit";
import type { ComposerAt } from "./composerAt";
import { pendingAt, useReviewUi } from "./reviewUi";

/** One stored comment, as a card or as its edit form, by what the page is doing. */
export function CommentItem({
  comment,
  under,
}: {
  readonly comment: Comment;
  readonly under?: boolean | undefined;
}) {
  const ui = useReviewUi();
  if (ui.editing?.includes(comment.id) === true) {
    return (
      <CommentEdit
        comment={comment}
        text={ui.editText?.[comment.id]}
        bring={ui.editOpened === comment.id}
        onBrought={() => {
          ui.onEditBrought?.(comment.id);
        }}
        failure={ui.failures?.[`edit:${comment.id}`]}
        onText={(text) => {
          ui.onEditText?.(comment.id, text);
        }}
        onSave={(body) => {
          ui.onSave?.(comment.id, body);
        }}
        onCancel={() => {
          ui.onCancelEdit?.(comment.id);
        }}
      />
    );
  }
  return (
    <CommentCard
      comment={comment}
      under={under}
      failure={ui.failures?.[`comment:${comment.id}`]}
      onEdit={() => {
        ui.onEdit?.(comment.id);
      }}
      onDelete={() => {
        ui.onDelete?.(comment.id);
      }}
    />
  );
}

interface CommentItemsProps {
  /** The stored comments at the anchor. */
  readonly comments: readonly Comment[] | null;
  /**
   * The anchor, for the comments the reader wrote there that the server has not
   * stored. They follow the stored ones. A list of comments that cannot be
   * written to leaves it out.
   */
  readonly at?: ComposerAt | undefined;
  /**
   * Whether the comment written at an anchor has no place of its own on the
   * page, so it is listed here. A comment sent from a removed row is drawn
   * under that row, and one whose row the page does not draw has nowhere else.
   */
  readonly unplaced?: ((at: ComposerAt) => boolean) | undefined;
  /**
   * Whether the list is drawn directly under the line or passage its comments
   * quote, so the cards leave the quote out. A list that is not keeps it.
   */
  readonly under?: boolean | undefined;
}

/** Comments, one after another, the unstored ones last. */
export function CommentItems({
  comments,
  at,
  unplaced,
  under,
}: CommentItemsProps) {
  const ui = useReviewUi();
  const pending =
    at === undefined
      ? []
      : [
          ...pendingAt(ui, at),
          ...(ui.pending ?? []).filter((p) => unplaced?.(p.at) === true),
        ];
  return (
    <>
      {(comments ?? []).map((comment) => (
        <CommentItem key={comment.id} comment={comment} under={under} />
      ))}
      {pending.map((p) => (
        <CommentCard
          key={p.comment.id}
          comment={p.comment}
          state={p.state}
          under={under}
          failure={ui.failures?.[`comment:${p.comment.id}`]}
          onRetry={() => {
            ui.onRetry?.(p.comment.id);
          }}
          onDelete={() => {
            ui.onDelete?.(p.comment.id);
          }}
        />
      ))}
    </>
  );
}

interface CommentGroupProps extends CommentItemsProps {
  /** The element id of the group, which a comment's answer replaces. */
  readonly id: string;
}

/** The comments at one anchor, in an element a composer's answer replaces. */
export function CommentGroup({
  id,
  comments,
  at,
  unplaced,
  under,
}: CommentGroupProps) {
  return (
    <div id={id}>
      <CommentItems
        comments={comments}
        at={at}
        unplaced={unplaced}
        under={under}
      />
    </div>
  );
}

/**
 * The row of a code table that holds the comments under one line, and so
 * draws them with no quote.
 */
export function ThreadRow({
  id,
  comments,
  at,
}: Omit<CommentGroupProps, "under">) {
  return (
    <tr className="thread" id={id}>
      <td colSpan={3}>
        <div className="thread-body">
          <CommentItems comments={comments} at={at} under />
        </div>
      </td>
    </tr>
  );
}
