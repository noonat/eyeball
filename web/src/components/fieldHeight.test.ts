import { expect, test } from "vitest";
import { fieldHeight } from "./fieldHeight";

// The starting field is 64 pixels, and a phone with its keyboard up shows 464,
// so the cap is 232. The field has a 1 pixel border on each side.

test("an empty field is the starting height", () => {
  expect(fieldHeight(0, 2, 64, 232)).toEqual({ height: 64, capped: false });
  // Two lines of 24 pixels and 16 of padding, which the border pushes past 64.
  expect(fieldHeight(64, 2, 64, 232)).toEqual({ height: 66, capped: false });
});

test("a field under the cap takes its text and its borders", () => {
  expect(fieldHeight(120, 2, 64, 232)).toEqual({ height: 122, capped: false });
});

test("a field at the cap is not cut", () => {
  expect(fieldHeight(230, 2, 64, 232)).toEqual({ height: 232, capped: false });
  expect(fieldHeight(231, 2, 64, 232)).toEqual({ height: 232, capped: true });
});

test("a field over the cap stops at it and scrolls inside", () => {
  expect(fieldHeight(900, 2, 64, 232)).toEqual({ height: 232, capped: true });
});

test("a cap under the starting height leaves the starting height", () => {
  expect(fieldHeight(0, 2, 64, 40)).toEqual({ height: 64, capped: false });
  expect(fieldHeight(300, 2, 64, 40)).toEqual({ height: 64, capped: true });
});
