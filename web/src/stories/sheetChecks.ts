import { expect, within } from "storybook/test";
import { missingStates, type ScreenState } from "./ScreenSheet";
import type { Entry } from "./Sheet";

/**
 * A phone frame's scroller scrolls inside it, which a fixed 800 pixel height
 * needs. The real page's rules, which let the document scroll, are scoped to
 * html[data-shell], and an unscoped one turned this scroller to visible and let
 * content run past the frame.
 */
export async function checkFrameScroll(
  canvasElement: HTMLElement,
): Promise<void> {
  // A frame that holds a bar and no screen has no scroller, so the check reads
  // the frames that do and fails a sheet with none.
  const scrollers = canvasElement.querySelectorAll(".phone .scroll");
  if (scrollers.length === 0) {
    throw new Error("no phone frame holds a .scroll");
  }
  for (const scroll of scrollers) {
    await expect(getComputedStyle(scroll).overflowY).toBe("auto");
  }
}

/**
 * What every screen sheet has to hold: each state names a story that exists,
 * and has a 390 pixel phone frame and a Full screen button in each theme.
 */
export async function checkSheet(
  canvasElement: HTMLElement,
  all: readonly Entry[],
  states: readonly ScreenState[],
): Promise<void> {
  const canvas = within(canvasElement);
  await expect(missingStates(all, states)).toEqual([]);
  await expect(canvasElement.querySelectorAll(".phone")).toHaveLength(
    states.length * 2,
  );
  await expect(
    canvas.getAllByRole("link", { name: /full screen$/i }),
  ).toHaveLength(states.length * 2);
  for (const phone of canvasElement.querySelectorAll(".phone")) {
    await expect(phone.getAttribute("data-theme")).toMatch(/^(light|dark)$/);
  }
  await checkFrameScroll(canvasElement);
}
