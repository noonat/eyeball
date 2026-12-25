import { useEffect, useLayoutEffect, useRef, type ComponentProps } from "react";
import { fieldHeight } from "./fieldHeight";
import { fitAboveKeyboard } from "./keyboardScroll";

/**
 * Half of what the phone shows. `visualViewport.height` is the visible height,
 * which shrinks when the keyboard is up. CSS cannot read it: `dvh` and `svh`
 * on iOS do not shrink for the keyboard, since it overlays the layout viewport.
 */
function cap(): number {
  return Math.floor((window.visualViewport?.height ?? window.innerHeight) / 2);
}

/**
 * The width each field had when it was last sized. A turned phone rewraps the
 * text, so a field whose width changed is sized again on a viewport resize
 * even without the focus. A keyboard or a pinch zoom does not change it.
 */
const sizedAt = new WeakMap<HTMLTextAreaElement, number>();

/**
 * Sets the field's height to its text, from the starting height to the cap,
 * and returns whether the height changed, or null when the field is not drawn.
 * A field inside a closed fold or a hidden parent measures a `scrollHeight` of
 * zero, which would leave it at the starting height with its text cut and
 * nothing to measure it again on show, so it is left unsized for the next
 * layout effect, focus or input. The field is set to `height: auto` to measure,
 * which can shorten the document and clamp the page's scroll position, so the
 * position is put back in the same task, before any paint.
 */
function size(field: HTMLTextAreaElement): boolean | null {
  if (field.getClientRects().length === 0) {
    return null;
  }
  const before = field.style.height;
  const x = window.scrollX;
  const y = window.scrollY;
  field.style.height = "auto";
  if (field.scrollHeight === 0) {
    field.style.height = before;
    return null;
  }
  const style = getComputedStyle(field);
  const start = Number.parseFloat(style.minHeight);
  const borders =
    Number.parseFloat(style.borderTopWidth) +
    Number.parseFloat(style.borderBottomWidth);
  const next = fieldHeight(
    field.scrollHeight,
    borders,
    Number.isFinite(start) ? start : 0,
    cap(),
  );
  sizedAt.set(field, field.clientWidth);
  field.style.height = `${next.height}px`;
  field.style.overflowY = next.capped ? "auto" : "hidden";
  if (window.scrollX !== x || window.scrollY !== y) {
    window.scrollTo({ left: x, top: y, behavior: "instant" });
  }
  return field.style.height !== before;
}

/**
 * Sizes the field and, when the height changed under the reader's typing, fits
 * its form above the keyboard again, since a line added by typing fires none of
 * the events that `keepAboveKeyboard` listens to after the first key. A field
 * without the focus, such as a draft restored on load, never scrolls the page.
 * Returns whether the field was drawn and so sized.
 */
function grow(field: HTMLTextAreaElement): boolean {
  const changed = size(field);
  if (changed === null) {
    return false;
  }
  const form = field.closest("form");
  if (changed && form !== null && document.activeElement === field) {
    fitAboveKeyboard(form);
  }
  return true;
}

/**
 * A `textarea.field` that is as tall as its text, from the starting height to
 * half of the visible height, and scrolls inside past that. A script sets the
 * height, not `field-sizing: content`: whether the installed app's WebKit has
 * that property is not known, and the script is needed to scroll the page after
 * each growth anyway. The field is sized before the first paint and on every
 * change of `value`, so a form opened with a long comment starts grown, on each
 * `input` (the value that comes back from the page is then not measured again),
 * and when it gains the focus, which sizes a field that was not drawn before.
 * A visual viewport resize sizes only the field with the focus, since the
 * review's box sits above every file and a re-cap of it on each keyboard or
 * pinch would move everything below it.
 */
export function GrowField(props: ComponentProps<"textarea">) {
  const ref = useRef<HTMLTextAreaElement>(null);
  const { value, onInput } = props;
  // Runs after every render and sizes only when `value` is not the one the
  // field was last sized for, since the lint rule for effect dependencies
  // refuses a `value` the effect does not read. The record is a wrapper so that
  // "never sized" (null) differs from "sized for no value", which an
  // uncontrolled field is, and the first run always sizes. `onInput` records
  // the value it sized for, so a controlled field is not measured a second time
  // when the change it made comes back as `value`.
  const sized = useRef<{ readonly value: typeof value } | null>(null);
  useLayoutEffect(() => {
    if (
      ref.current === null ||
      (sized.current !== null && sized.current.value === value)
    ) {
      return;
    }
    // A field that is not drawn is not recorded, so the next render tries again.
    sized.current = grow(ref.current) ? { value } : null;
  });
  // A field grown with no keyboard shrinks to the cap when the keyboard comes
  // up. The keyboard goes down because the field blurred, so that resize
  // arrives unfocused and the field stays at the cap, scrolling inside, until
  // its next focus sizes it. A field that was not given a new width is left
  // alone without the focus, since re-capping the review's box would move every
  // row below it; one that was, by a turned phone, is sized, since its text
  // rewrapped and would be hidden by the old height.
  useEffect(() => {
    const view = window.visualViewport;
    const field = ref.current;
    if (view === null || field === null) {
      return undefined;
    }
    const again = (): void => {
      if (
        document.activeElement === field ||
        field.clientWidth !== sizedAt.get(field)
      ) {
        size(field);
      }
    };
    view.addEventListener("resize", again);
    return () => {
      view.removeEventListener("resize", again);
    };
  }, []);
  return (
    <textarea
      {...props}
      ref={ref}
      className="field"
      onFocus={(event) => {
        size(event.currentTarget);
        props.onFocus?.(event);
      }}
      onInput={(event) => {
        sized.current = {
          value: value === undefined ? undefined : event.currentTarget.value,
        };
        grow(event.currentTarget);
        onInput?.(event);
      }}
    />
  );
}
