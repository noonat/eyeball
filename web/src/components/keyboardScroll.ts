import { headBottom } from "../../ts/head";

/** The vertical extent of something on screen, in layout viewport pixels. */
export interface Span {
  readonly top: number;
  readonly bottom: number;
}

// How far a form's foot clears the keyboard's edge, so its buttons are not
// flush against it.
const clearance = 12;

/**
 * How far to scroll down, in pixels, so a form sits above the keyboard. The
 * keyboard covers the layout viewport below the visual viewport's bottom, which
 * is `offsetTop + height`. The form's foot is brought above that, with 12 px
 * to spare, but never so far that its top goes under the header: a form taller
 * than the space left shows its top, where the reader is typing. Zero when the
 * form already clears the keyboard.
 */
export function scrollPastKeyboard(
  form: Span,
  visible: Span,
  header: number,
): number {
  // A form whose foot is on screen is left where it is, flush with the edge
  // too: without a keyboard that is where the first scroll put it.
  if (form.bottom <= visible.bottom) {
    return 0;
  }
  const over = form.bottom + clearance - visible.bottom;
  return Math.max(0, Math.min(over, form.top - header));
}

// How long a form waits for the keyboard to come up. iOS reports the visual
// viewport's new height after its animation, about a third of a second, and a
// form refocused with the keyboard up has the height already.
const wait = 2000;

/**
 * Keeps a form above the keyboard that its field's focus brings up. iOS lays
 * the keyboard over the page without resizing the layout viewport, and a focus
 * with `preventScroll` leaves iOS no reason to scroll the field clear of it, so
 * a form scrolled to the foot of the screen ends up under the keyboard. The
 * visual viewport shrinks when the keyboard is up, and the form is scrolled
 * clear of its new edge. It looks once for the height now, and again at each
 * resize for a short while, and stops when the reader scrolls or types.
 * Without a visual viewport there is nothing to do.
 */
export function keepAboveKeyboard(form: HTMLElement): void {
  const view = window.visualViewport;
  if (view === null) {
    return;
  }
  const fit = (): void => {
    fitAboveKeyboard(form, view);
  };
  const reader = ["wheel", "touchstart", "keydown"];
  const stop = (): void => {
    window.clearTimeout(timer);
    view.removeEventListener("resize", fit);
    for (const name of reader) {
      document.removeEventListener(name, stop, true);
    }
  };
  const timer = window.setTimeout(stop, wait);
  view.addEventListener("resize", fit);
  for (const name of reader) {
    document.addEventListener(name, stop, { capture: true, passive: true });
  }
  window.requestAnimationFrame(fit);
}

/** The part of the visual viewport that `fitAboveKeyboard` reads. */
export interface Visible {
  readonly offsetTop: number;
  readonly height: number;
}

/**
 * One pass of the fit `keepAboveKeyboard` repeats: scrolls the page so the
 * form's foot is above the keyboard's edge, and does nothing when it already
 * is. A form that grows as its field takes a line calls it directly, since the
 * listeners `keepAboveKeyboard` leaves on a visual viewport resize are gone
 * after the first key.
 */
export function fitAboveKeyboard(
  form: HTMLElement,
  view: Visible | null = window.visualViewport,
): void {
  if (view === null) {
    return;
  }
  const by = scrollPastKeyboard(
    form.getBoundingClientRect(),
    { top: view.offsetTop, bottom: view.offsetTop + view.height },
    headBottom(),
  );
  if (by > 0) {
    window.scrollBy(0, by);
  }
}
