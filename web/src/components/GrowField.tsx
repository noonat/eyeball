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
 * Sets the field's height to its text, from the starting height to the cap,
 * and returns whether the height changed. The field is set to `height: auto`
 * to measure, which can shorten the document and clamp the page's scroll
 * position, so the position is put back in the same task, before any paint.
 */
function size(field: HTMLTextAreaElement): boolean {
  const before = field.style.height;
  const x = window.scrollX;
  const y = window.scrollY;
  field.style.height = "auto";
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
 */
function grow(field: HTMLTextAreaElement): void {
  const changed = size(field);
  const form = field.closest("form");
  if (changed && form !== null && document.activeElement === field) {
    fitAboveKeyboard(form);
  }
}

/**
 * A `textarea.field` that is as tall as its text, from the starting height to
 * half of the visible height, and scrolls inside past that. A script sets the
 * height, not `field-sizing: content`: whether the installed app's WebKit has
 * that property is not known, and the script is needed to scroll the page after
 * each growth anyway. The field is sized before the first paint and on every
 * change of `value`, so a form opened with a long comment starts grown, and on
 * each `input` for a field whose text the page does not hold.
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
    sized.current = { value };
    grow(ref.current);
  });
  // A field grown with no keyboard shrinks to the cap when the keyboard comes
  // up, and one capped by a keyboard grows again when it goes down.
  useEffect(() => {
    const view = window.visualViewport;
    const field = ref.current;
    if (view === null || field === null) {
      return undefined;
    }
    const again = (): void => {
      size(field);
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
