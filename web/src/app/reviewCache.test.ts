import { expect, test } from "vitest";
import type { Comment, Review } from "../api/types";
import { reviewCode, reviewDeferred } from "../fixtures";
import {
  findComment,
  placeComment,
  removeComment,
  replaceComment,
  changeBody,
  withBodies,
} from "./reviewCache";
import { requestAt } from "./reviewDrafts";

const stored: Comment = {
  id: "9",
  href: "/api/reviews/1/comments/9",
  where: "line 2",
  quoted: "",
  body: "Why two?",
  html: "<p>Why two?</p>\n",
  late: false,
  editable: true,
};

// A deferred card of the long review, with the body the app fetched for it,
// which is the body of a card of a short one.
function fetchedBody(): { review: Review; path: string; merged: Review } {
  const card = reviewDeferred.cards?.[0];
  const body = reviewCode.cards?.[0]?.body;
  if (card === undefined || body === undefined || body === null) {
    throw new Error("the fixtures lack a card and a body");
  }
  return {
    review: reviewDeferred,
    path: card.path,
    merged: withBodies(reviewDeferred, { [card.path]: body }),
  };
}

test("a body fetched for a deferred card is merged into the round", () => {
  const { review, merged } = fetchedBody();
  expect(review.cards?.[0]?.body).toBeNull();
  expect(merged.cards?.[0]?.body?.kind).toBe("rows");
});

test("a comment written on a fetched body is placed in that body, and the merge into a newer round keeps it", () => {
  const { review, path, merged } = fetchedBody();
  const card = merged.cards?.[0];
  const old = card?.body;
  if (card === undefined || old === null || old === undefined) {
    throw new Error("the merged round has no body");
  }
  const body = changeBody(review, card, old, (round) =>
    placeComment(round, { level: "line", path, line: 2 }, stored, 1),
  );
  const thread = body.threads?.find((t) => t.line === 2);
  expect(thread?.comments?.map((c) => c.id)).toEqual(["9"]);
  // A round fetched again has no bodies, and the merge puts the body back with
  // its comment.
  const again = withBodies({ ...review, stamp: "newer" }, { [path]: body });
  expect(findComment(again, "9")?.body).toBe("Why two?");
});

test("two comments placed one after the other in a body are both kept", () => {
  const { review, path, merged } = fetchedBody();
  const card = merged.cards?.[0];
  const old = card?.body;
  if (card === undefined || old === null || old === undefined) {
    throw new Error("the merged round has no body");
  }
  const place = (id: string) => (round: Review) =>
    placeComment(round, { level: "line", path, line: 2 }, { ...stored, id }, 1);
  const first = changeBody(review, card, old, place("9"));
  const second = changeBody(review, card, first, place("10"));
  expect(
    second.threads?.find((t) => t.line === 2)?.comments?.map((c) => c.id),
  ).toEqual(["9", "10"]);
});

test("a comment on a fetched body is edited and deleted there", () => {
  const { path, merged } = fetchedBody();
  const placed = placeComment(
    merged,
    { level: "line", path, line: 2 },
    stored,
    1,
  );
  const edited = replaceComment(
    placed,
    { ...stored, body: "Why two lines?" },
    1,
  );
  expect(findComment(edited, "9")?.body).toBe("Why two lines?");
  const gone = removeComment(edited, "9", 0);
  expect(findComment(gone, "9")).toBeUndefined();
});

test("a card that has its own body keeps it", () => {
  const card = reviewCode.cards?.[0];
  if (card === undefined || card.body === null) {
    throw new Error("the fixture lacks a card with a body");
  }
  const merged = withBodies(reviewCode, {
    [card.path]: { ...card.body, mode: "changed" },
  });
  expect(merged.cards?.[0]?.body).toEqual(card.body);
});

const sent: Comment = { ...stored, id: "901" };

test("a comment sent from a removed row is placed in that row's thread", () => {
  const card = reviewCode.cards?.find((c) => c.path.endsWith("worker.go"));
  if (card === undefined || card.body === null) {
    throw new Error("the fixture lacks the worker card");
  }
  const at = { level: "file", path: card.path, oldLine: 3 } as const;
  const once = placeComment(reviewCode, at, sent, 2);
  const twice = placeComment(once, at, { ...sent, id: "902" }, 3);
  const body = twice.cards?.find((c) => c.id === card.id)?.body;
  const thread = body?.threads?.find((t) => t.old_line === 3);
  expect(thread?.comments?.map((c) => c.id)).toEqual(["901", "902"]);
  expect(thread?.line).toBe(0);
  expect(thread?.id).toBe(`thread-${card.id.replace(/^file-/, "")}-o3`);
  expect((body?.comments ?? []).map((c) => c.id)).not.toContain("901");
  // The line threads keep their place before it.
  expect(body?.threads?.map((t) => t.old_line)).toEqual([0, 3]);
});

test("a comment sent from a removed row the card does not draw goes to the file's list", () => {
  const card = reviewCode.cards?.find((c) => c.path.endsWith("worker.go"));
  if (card === undefined) {
    throw new Error("the fixture lacks the worker card");
  }
  const at = { level: "file", path: card.path, oldLine: 99 } as const;
  const body = placeComment(reviewCode, at, sent, 2).cards?.find(
    (c) => c.id === card.id,
  )?.body;
  expect(body?.comments?.map((c) => c.id)).toContain("901");
  expect(body?.threads?.some((t) => t.old_line === 99)).toBe(false);
});

test("a comment sent from the file itself is not placed in a removed row's thread", () => {
  const card = reviewCode.cards?.find((c) => c.path.endsWith("worker.go"));
  if (card === undefined) {
    throw new Error("the fixture lacks the worker card");
  }
  const at = { level: "file", path: card.path } as const;
  const body = placeComment(reviewCode, at, sent, 2).cards?.find(
    (c) => c.id === card.id,
  )?.body;
  expect(body?.comments?.map((c) => c.id)).toContain("901");
  expect(body?.threads?.some((t) => t.old_line > 0)).toBe(false);
});

test("threads on removed rows are kept in the order of their old lines", () => {
  const card = reviewCode.cards?.find((c) => c.path.endsWith("worker.go"));
  const del = card?.body?.rows?.find((row) => row.kind === "del");
  if (card === undefined || card.body === null || del === undefined) {
    throw new Error("the fixture lacks a removed row on the worker card");
  }
  const body = {
    ...card.body,
    rows: [...(card.body.rows ?? []), { ...del, number: 5 }],
  };
  const round: Review = {
    ...reviewCode,
    cards: (reviewCode.cards ?? []).map((c) =>
      c.id === card.id ? { ...c, body } : c,
    ),
  };
  const place = (review: Review, oldLine: number, id: string) =>
    placeComment(
      review,
      { level: "file", path: card.path, oldLine },
      { ...sent, id },
      3,
    );
  const placed = place(place(round, 5, "910"), 3, "911");
  const threads = placed.cards?.find((c) => c.id === card.id)?.body?.threads;
  expect(threads?.map((t) => t.old_line)).toEqual([0, 3, 5]);
});

test("a comment sent from a removed row in the other comparison lands in no row's thread", () => {
  const card = reviewCode.cards?.find((c) => c.path.endsWith("worker.go"));
  if (card === undefined) {
    throw new Error("the fixture lacks the worker card");
  }
  const request = {
    round: 2,
    level: "file",
    path: card.path,
    start: 0,
    end: 0,
    old_line: 3,
    against: "base",
    body: "Why?",
    submission: "k",
  } as const;
  // The page is on the previous round, where row 3 is a different line.
  const at = requestAt(request, "");
  const body = placeComment(reviewCode, at, sent, 2).cards?.find(
    (c) => c.id === card.id,
  )?.body;
  expect((body?.comments ?? []).map((c) => c.id)).toContain("901");
  expect(body?.threads?.some((t) => t.old_line === 3)).toBe(false);
});

test("a comment sent from a number that is only an added row goes to the file's list", () => {
  const card = reviewCode.cards?.find((c) => c.path.endsWith("worker.go"));
  const rows = card?.body?.rows ?? [];
  if (card === undefined) {
    throw new Error("the fixture lacks the worker card");
  }
  // The card has added rows 4 to 6, and its only removed row is 3.
  expect(rows.some((r) => r.kind === "add" && r.number === 4)).toBe(true);
  expect(rows.some((r) => r.kind === "del" && r.number === 4)).toBe(false);
  const at = { level: "file", path: card.path, oldLine: 4 } as const;
  const body = placeComment(reviewCode, at, sent, 2).cards?.find(
    (c) => c.id === card.id,
  )?.body;
  expect((body?.comments ?? []).map((c) => c.id)).toContain("901");
  expect(body?.threads?.some((t) => t.old_line === 4)).toBe(false);
});
