/** The Edit the reader tapped, and the round it was tapped on. */
export interface Tapped {
  readonly id: string;
  readonly round: string;
}

/**
 * The comment whose form is to be brought into view: the one tapped, on the
 * round it was tapped on. A round that moves on leaves no tap behind.
 */
export function editOpenedFor(
  tapped: Tapped | undefined,
  round: string,
): string | undefined {
  return tapped?.round === round ? tapped.id : undefined;
}

/**
 * The tap once its form was brought into view or closed. Another comment's tap
 * is kept, since two forms can be open and only the one just tapped is new.
 */
export function clearBrought(
  tapped: Tapped | undefined,
  id: string,
): Tapped | undefined {
  return tapped?.id === id ? undefined : tapped;
}

/**
 * The edit forms left once a round is taken up: those of comments it still has.
 * An emptied form for a comment another client deleted would otherwise hide the
 * decision bar with no form drawn.
 */
export function pruneEdits(
  edits: Readonly<Record<string, string>>,
  has: (id: string) => boolean,
): Readonly<Record<string, string>> {
  return Object.fromEntries(Object.entries(edits).filter(([id]) => has(id)));
}
