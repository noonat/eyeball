import type { Comment, Review } from "../api/types";

/** A stored comment, as a round's view sends it. */
export function stored(
  id: number,
  where: string,
  body: string,
  editable = true,
): Comment {
  return {
    id: String(id),
    href: `/reviews/8/comments/${id}`,
    where,
    quoted: "",
    body,
    html: `<p>${body}</p>\n`,
    late: !editable,
    editable,
  };
}

/**
 * A review with a thread under a card's removed row. The server sends no such
 * thread until it stores a comment's old line, so the scene is patched here,
 * with the shape the server will send.
 */
export function withRemovedThread(
  review: Review,
  path: string,
  oldLine: number,
  comments: readonly Comment[],
): Review {
  return {
    ...review,
    cards: (review.cards ?? []).map((card) => {
      if (card.path !== path || card.body === null) {
        return card;
      }
      const key = card.id.replace(/^file-/, "");
      const thread = {
        id: `thread-${key}-o${oldLine}`,
        line: 0,
        old_line: oldLine,
        comments: [...comments],
      };
      return {
        ...card,
        body: { ...card.body, threads: [...(card.body.threads ?? []), thread] },
      };
    }),
  };
}

/** A review with comments added to a card's own list at the file's foot. */
export function withFileComments(
  review: Review,
  path: string,
  comments: readonly Comment[],
): Review {
  return {
    ...review,
    cards: (review.cards ?? []).map((card) =>
      card.path !== path || card.body === null
        ? card
        : {
            ...card,
            body: {
              ...card.body,
              comments: [...(card.body.comments ?? []), ...comments],
            },
          },
    ),
  };
}
