/** The height a growing field takes, and whether its text is cut by the cap. */
export interface FieldSize {
  readonly height: number;
  /** The text is taller than the cap, so the field scrolls inside. */
  readonly capped: boolean;
}

/**
 * The height, in pixels, to give a field whose text measures `scrollHeight`
 * with `height: auto`. A `border-box` field adds its borders to that, and it
 * never goes under the starting height. The cap is raised to the starting
 * height when it is lower, since a short screen must not shrink the field
 * below what an empty form has.
 */
export function fieldHeight(
  scrollHeight: number,
  borders: number,
  start: number,
  cap: number,
): FieldSize {
  const limit = Math.max(start, cap);
  const wanted = Math.max(start, scrollHeight + borders);
  return { height: Math.min(wanted, limit), capped: wanted > limit };
}
