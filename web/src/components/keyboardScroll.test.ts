import { expect, test } from "vitest";
import { scrollPastKeyboard } from "./keyboardScroll";

// The keyboard covers everything below the visual viewport's bottom. A phone
// 800 high with a 336 keyboard leaves 464 visible, and the header is 51.
const visible = { top: 0, bottom: 464 };

test("a form already above the keyboard does not scroll", () => {
  expect(scrollPastKeyboard({ top: 100, bottom: 250 }, visible, 51)).toBe(0);
  // Its foot is clear of the edge with room to spare.
  expect(scrollPastKeyboard({ top: 200, bottom: 440 }, visible, 51)).toBe(0);
});

test("a form flush with the visible edge stays, and one past it clears it", () => {
  expect(scrollPastKeyboard({ top: 300, bottom: 464 }, visible, 51)).toBe(0);
  expect(scrollPastKeyboard({ top: 300, bottom: 465 }, visible, 51)).toBe(13);
});

test("a form at the foot of the screen scrolls up by what the keyboard covers", () => {
  // Brought in at the bottom edge of the 800 screen, 150 tall.
  const form = { top: 650, bottom: 800 };
  expect(scrollPastKeyboard(form, visible, 51)).toBe(800 + 12 - 464);
});

test("a form taller than the space shows its top under the header, no higher", () => {
  const form = { top: 300, bottom: 800 };
  // Clearing the keyboard would take 348, but the top is only 249 below the
  // header.
  expect(scrollPastKeyboard(form, visible, 51)).toBe(249);
});

test("a form whose top is already at the header does not scroll", () => {
  expect(scrollPastKeyboard({ top: 51, bottom: 700 }, visible, 51)).toBe(0);
});

test("a shifted visual viewport measures from its own bottom", () => {
  const shifted = { top: 120, bottom: 584 };
  expect(scrollPastKeyboard({ top: 500, bottom: 640 }, shifted, 51)).toBe(68);
});
