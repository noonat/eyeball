import type { CardBody } from "../api/types";

/**
 * Whether a card's rows hold a removed row with this number. The server puts a
 * comment made on a removed row under it by this test and by the comparison
 * the comment was made in. The app checks the comparison where it picks the
 * comment's anchor (`requestAt`), so a comment given a removed row's anchor is
 * the page's own. A comment whose row is not drawn is listed with the file's.
 */
export function drawsRemoved(body: CardBody, oldLine: number): boolean {
  return (body.rows ?? []).some(
    (row) => row.kind === "del" && row.number === oldLine,
  );
}
