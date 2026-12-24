import { afterEach, expect, test } from "vitest";
import { forget, recall, remember } from "../../ts/storage";
import { reviewCode } from "../fixtures";
import {
  anchorOf,
  draftKey,
  queryOf,
  readDrafts,
  recallDrafts,
  requestAt,
  requestOf,
  storeDrafts,
  valuesOf,
} from "./reviewDrafts";
import { draftOf, outboxOf, pendingOf, reopenAt } from "./useReview";

const key = draftKey("7", 1);

afterEach(() => {
  forget(key);
});

// What the template page saved for one round, as its script wrote it: the
// verdict's note, which the app no longer keeps, the review's box, the composer with the query it was opened
// by, an edit form by its comment, and a card it could not send with the form it
// came from.
const template = {
  note: "A note in progress",
  review: "Half a review comment",
  anchored: {
    query: { path: "a.txt", level: "line", start: "2" },
    text: "About line two",
  },
  edits: { "5": "Edited text" },
  unsent: [
    {
      action: "/reviews/7/comments",
      target: "#comments-review",
      where: "This review",
      values: {
        round: "1",
        level: "review",
        body: "Never sent",
        submission: "first-key",
      },
    },
  ],
};

test("a draft of the template's parts is restored, and its verdict note is dropped", () => {
  remember(key, template);
  const saved = recallDrafts("7", 1);
  expect("note" in saved).toBe(false);
  expect(saved.review).toBe("Half a review comment");
  expect(saved.anchored?.text).toBe("About line two");
  expect(anchorOf(saved.anchored?.query ?? {})).toEqual({
    level: "line",
    path: "a.txt",
    line: 2,
  });
  expect(saved.edits).toEqual({ "5": "Edited text" });
  expect(saved.unsent).toEqual(template.unsent);
});

test("the unsent card's retry sends the key it was first sent under", () => {
  remember(key, template);
  const [item] = outboxOf(recallDrafts("7", 1).unsent ?? []);
  if (item === undefined) {
    throw new Error("the card was not restored");
  }
  expect(item.state).toBe("unsent");
  expect(item.request.submission).toBe("first-key");
  expect(item.request.body).toBe("Never sent");
  expect(item.where).toBe("This review");
  // Saved again, as the app saves a card, it keeps the same key, and the
  // values read back make the same request.
  const again = valuesOf(item.request);
  expect(again["submission"]).toBe("first-key");
  expect(requestOf(again)).toEqual(item.request);
});

test("a draft the app saves is the shape the template reads", () => {
  const saved = draftOf(
    {
      reviewText: "Half a review comment",
      composer: { level: "line", path: "a.txt", line: 2 },
      composerText: "About line two",
      edits: { "5": "Edited text" },
      outbox: [
        {
          id: "pending-1",
          request: {
            round: 1,
            level: "review",
            path: "",
            start: 0,
            end: 0,
            old_line: 0,
            against: "",
            body: "Never sent",
            submission: "first-key",
          },
          where: "This review",
          state: "unsent",
        },
        {
          id: "pending-2",
          request: {
            round: 1,
            level: "review",
            path: "",
            start: 0,
            end: 0,
            old_line: 0,
            against: "",
            body: "Still on its way",
            submission: "second-key",
          },
          where: "This review",
          state: "sending",
        },
      ],
    },
    { ...reviewCode, id: "7" },
    "",
  );
  storeDrafts("7", 1, saved);
  expect(recall(key)).toEqual({
    review: "Half a review comment",
    anchored: template.anchored,
    edits: { "5": "Edited text" },
    unsent: template.unsent,
  });
});

test("a draft with nothing in it is forgotten", () => {
  remember(key, template);
  storeDrafts("7", 1, {});
  expect(recall(key)).toBeNull();
});

test("a part with the wrong shape is dropped alone", () => {
  const saved = readDrafts({
    review: "Kept",
    anchored: { query: "x", text: 4 },
    edits: { "1": "kept", "2": 9 },
    unsent: [{ action: "x" }, template.unsent[0]],
  });
  expect(saved.review).toBe("Kept");
  expect(saved.anchored).toBeUndefined();
  expect(saved.edits).toEqual({ "1": "kept" });
  expect(saved.unsent).toEqual(template.unsent);
});

test("the query a tap opened a composer with is the template's", () => {
  expect(queryOf({ level: "line", path: "a.txt", line: 2 }, "base")).toEqual({
    level: "line",
    path: "a.txt",
    start: "2",
  });
  expect(
    queryOf({ level: "passage", path: "d.md", first: 3, last: 5 }, ""),
  ).toEqual({ level: "passage", path: "d.md", start: "3", end: "5" });
  expect(queryOf({ level: "file", path: "a.txt", oldLine: 3 }, "base")).toEqual(
    { level: "file", path: "a.txt", oldline: "3", against: "base" },
  );
  expect(queryOf({ level: "file", path: "a.txt" }, "base")).toEqual({
    level: "file",
    path: "a.txt",
  });
});

const removedRequest = {
  round: 2,
  level: "file",
  path: "a.go",
  start: 0,
  end: 0,
  old_line: 3,
  against: "",
  body: "Why?",
  submission: "k",
} as const;

test("a comment sent from a removed row is drawn at that row, and one sent from a file is not", () => {
  expect(requestAt(removedRequest, "")).toEqual({
    level: "file",
    path: "a.go",
    oldLine: 3,
  });
  expect(requestAt({ ...removedRequest, old_line: 0 }, "")).toEqual({
    level: "file",
    path: "a.go",
  });
});

test("a comment sent from a removed row in the other comparison is drawn with the file's", () => {
  const fromBase = { ...removedRequest, against: "base" };
  // The previous round's page, which the reader moved to after sending.
  expect(requestAt(fromBase, "")).toEqual({ level: "file", path: "a.go" });
  expect(requestAt(removedRequest, "base")).toEqual({
    level: "file",
    path: "a.go",
  });
  expect(requestAt(fromBase, "base")).toEqual({
    level: "file",
    path: "a.go",
    oldLine: 3,
  });
});

test("a round 1 comment from a removed row is the base's whichever address it was sent from", () => {
  const first = { ...removedRequest, round: 1 };
  const at = { level: "file", path: "a.go", oldLine: 3 };
  expect(requestAt({ ...first, against: "base" }, "")).toEqual(at);
  expect(requestAt({ ...first, against: "" }, "base")).toEqual(at);
});

test("an unsent removed-row comment restored on the other comparison is drawn with the file's", () => {
  const request = { ...removedRequest, against: "base" };
  const restored = outboxOf([
    { action: "", target: "", values: valuesOf(request), where: "a.go" },
  ]);
  expect(pendingOf(restored, "").map((p) => p.at)).toEqual([
    { level: "file", path: "a.go" },
  ]);
  expect(pendingOf(restored, "base").map((p) => p.at)).toEqual([
    { level: "file", path: "a.go", oldLine: 3 },
  ]);
});

test("a draft on a removed row reopens on it only on the comparison it was opened in", () => {
  const query = queryOf({ level: "file", path: "a.go", oldLine: 3 }, "base");
  const on = (against: string, round = 2) =>
    anchorOf(query, { against, round });
  expect(on("base")).toEqual({ level: "file", path: "a.go", oldLine: 3 });
  expect(on("")).toEqual({ level: "file", path: "a.go" });
  // A first round is the base's whatever the address says.
  expect(on("", 1)).toEqual({ level: "file", path: "a.go", oldLine: 3 });
  const previous = queryOf({ level: "file", path: "a.go", oldLine: 3 }, "");
  expect(anchorOf(previous, { against: "base", round: 2 })).toEqual({
    level: "file",
    path: "a.go",
  });
});

test("a removed row's draft is reopened on the file where the page reads the other comparison", () => {
  const card = reviewCode.cards?.find((c) => c.path.endsWith("worker.go"));
  if (card === undefined) {
    throw new Error("the fixture lacks the worker card");
  }
  const saved = {
    anchored: {
      query: queryOf({ level: "file", path: card.path, oldLine: 3 }, "base"),
      text: "Half a thought",
    },
  };
  const review = { ...reviewCode, round: 2 };
  expect(reopenAt(saved, review, "base")).toEqual({
    level: "file",
    path: card.path,
    oldLine: 3,
  });
  expect(reopenAt(saved, review, "")).toEqual({
    level: "file",
    path: card.path,
  });
});
