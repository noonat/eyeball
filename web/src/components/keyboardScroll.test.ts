import { afterEach, expect, test } from "vitest";
import { fitAboveKeyboard, scrollPastKeyboard } from "./keyboardScroll";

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

// fitAboveKeyboard reads the form's rectangle and scrolls the real page, so
// these tests lay a form out on a page that is taller than the window and give
// it a visual viewport that says the keyboard is up.

afterEach(() => {
  document.body.replaceChildren();
  window.scrollTo(0, 0);
});

/** A form `top` pixels down a page of 5000, `height` tall. */
function formAt(top: number, height: number): HTMLFormElement {
  const page = document.createElement("div");
  page.style.height = "5000px";
  page.style.position = "relative";
  const form = document.createElement("form");
  form.style.cssText = `position: absolute; left: 0; width: 100px; top: ${top}px; height: ${height}px`;
  page.append(form);
  document.body.append(page);
  return form;
}

test("a form whose foot is under the keyboard's edge is scrolled clear of it", () => {
  const form = formAt(700, 150);
  window.scrollTo(0, 400);
  // The foot is at 850 - 400 = 450 on screen, and the edge is at 300.
  fitAboveKeyboard(form, { offsetTop: 0, height: 300 });
  expect(form.getBoundingClientRect().bottom).toBe(300 - 12);
});

test("a form above the keyboard's edge is not scrolled", () => {
  const form = formAt(700, 150);
  window.scrollTo(0, 400);
  fitAboveKeyboard(form, { offsetTop: 0, height: 464 });
  expect(window.scrollY).toBe(400);
});

test("a page with no visual viewport is left alone", () => {
  const form = formAt(700, 150);
  window.scrollTo(0, 400);
  fitAboveKeyboard(form, null);
  expect(window.scrollY).toBe(400);
});
