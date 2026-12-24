import { expect, test } from "vitest";
import { clearBrought, editOpenedFor, pruneEdits } from "./editOpened";

test("a tap counts on the round it was made on and on no other", () => {
  const tapped = { id: "X", round: "5:1" };
  expect(editOpenedFor(tapped, "5:1")).toBe("X");
  expect(editOpenedFor(tapped, "5:2")).toBeUndefined();
  expect(editOpenedFor(tapped, "6:1")).toBeUndefined();
  expect(editOpenedFor(undefined, "5:1")).toBeUndefined();
});

test("a form brought into view clears its own tap and not another's", () => {
  const tapped = { id: "X", round: "5:1" };
  expect(clearBrought(tapped, "X")).toBeUndefined();
  expect(clearBrought(tapped, "Y")).toBe(tapped);
  expect(clearBrought(undefined, "X")).toBeUndefined();
});

test("an edit form for a comment the round no longer has is dropped", () => {
  const edits = { "1": "", "2": "kept text", "3": " " };
  expect(pruneEdits(edits, (id) => id === "2")).toEqual({ "2": "kept text" });
  expect(pruneEdits(edits, () => true)).toEqual(edits);
  expect(pruneEdits({}, () => false)).toEqual({});
});
