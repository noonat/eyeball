import { keepAboveKeyboard } from "./keyboardScroll";

/**
 * Brings a form into view and puts the focus in its field. A form that opens in
 * a fold opens the fold, which a draft reopened there would otherwise leave
 * shut around it. The field takes the focus without scrolling again, since the
 * scroll above has put it in view.
 *
 * `whole` scrolls the row or slot the form sits in, so a composer under a line
 * brings the line's comments with it. An edit form scrolls itself: the card it
 * replaced was taller, and with its top already above the header the form would
 * otherwise sit wholly out of view.
 */
export function bringIntoView(element: HTMLFormElement, whole = true): void {
  const fold = element.closest("details.fold");
  if (fold instanceof HTMLDetailsElement) {
    fold.open = true;
  }
  const opened = whole
    ? element.closest("tr.thread, .filecomposer, div[id^='thread-']")
    : null;
  (opened ?? element).scrollIntoView({ block: "nearest" });
  element.querySelector("textarea")?.focus({ preventScroll: true });
  // The scroll above puts the form at the screen's edge, where the keyboard
  // the focus brings up on a phone would cover it.
  keepAboveKeyboard(element);
}
