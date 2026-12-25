import type { CSSProperties, ReactNode } from "react";
import type { DocPart, DocPassage, DocTable } from "../api/types";
import { classes } from "../../ts/classes";
import { cx } from "./cx";

interface DocumentBodyProps {
  /** A markdown file rendered by the server, as its passages and folds. */
  readonly passages: readonly DocPart[];
  /**
   * What follows a passage as an element of its own, such as the comments on
   * it. A file page has none.
   */
  readonly renderAfter?: ((passage: DocPassage) => ReactNode) | undefined;
  /**
   * The file's path, for a document shown as the page itself, where no card
   * holds it. A tap on a passage reads the path from the nearest element that
   * carries one.
   */
  readonly path?: string | undefined;
  /** Whether a passage is the one a composer is open on, drawn selected. */
  readonly selected?: ((passage: DocPassage) => boolean) | undefined;
}

/**
 * A markdown file as a document. A passage's block element is drawn here, from
 * its range and whether it changed, and only what is inside it is the server's
 * markup. So a thread can sit between two passages as an element of its own,
 * and the stylesheet's rules about a passage's neighbors see the same
 * elements the template page had.
 *
 * This file holds the only components that insert markup as it is. The server
 * made it with goldmark, raw HTML off, and marked the words that changed, so it
 * is trusted only for that. Nothing else in the app may set markup:
 * `react/no-danger` is on, and .oxlintrc.json turns it off for this file
 * alone.
 */
export function DocumentBody({
  passages,
  renderAfter,
  selected,
  path,
}: DocumentBodyProps) {
  const draw = (part: DocPart, i: number) =>
    part.passage !== null ? (
      <Passage
        key={i}
        passage={part.passage}
        renderAfter={renderAfter}
        selected={selected}
      />
    ) : (
      <details key={i} className="fold">
        <summary>{part.fold?.length ?? 0} unchanged passages</summary>
        {(part.fold ?? []).map((passage, j) => (
          <Passage
            key={j}
            passage={passage}
            renderAfter={renderAfter}
            selected={selected}
          />
        ))}
      </details>
    );
  return (
    <div className="prose" data-path={path}>
      {runsOf(passages).map((run) =>
        run.table === null ? (
          run.parts.map(({ part, at }) => draw(part, at))
        ) : (
          // Keyed by the table, not by the first part's place: a comment saved
          // above the table can split a fold and move the place, and a box
          // that remounts loses its scroll position. The box is focusable so a
          // keyboard can scroll it when no card, composer or fold line is in it.
          <div
            key={`box-${run.table.key}`}
            className="tablebox"
            style={boxStyle(run.table)}
            role="group"
            aria-label="Table, scrolls sideways"
            tabIndex={0}
          >
            {run.parts.map(({ part, at }) => draw(part, at))}
          </div>
        ),
      )}
    </div>
  );
}

/** A style with custom properties, which React sets through the CSSOM. */
type Vars = CSSProperties & { readonly [name: `--${string}`]: number };

/** What sizes a table's box: the sum of its column weights, in characters. */
function boxStyle(table: DocTable): Vars {
  return { "--table-chars": table.chars };
}

interface Run {
  /** The table every part of the run belongs to, and null for plain parts. */
  readonly table: DocTable | null;
  /** The parts, each with its index in the document. */
  readonly parts: { readonly part: DocPart; readonly at: number }[];
}

/**
 * The table a part belongs to. A fold holds passages of one table or of none,
 * because the server breaks a fold at a table's edge.
 */
function tableOf(part: DocPart): DocTable | null {
  return (part.passage ?? part.fold?.[0])?.table ?? null;
}

/**
 * Cuts the parts into runs: each stretch of consecutive parts that share a
 * table key is one run, which the page draws in one box, and every part outside
 * a table is a run of its own.
 */
function runsOf(parts: readonly DocPart[]): Run[] {
  const runs: { table: DocTable | null; parts: Run["parts"][number][] }[] = [];
  parts.forEach((part, at) => {
    const table = tableOf(part);
    const last = runs[runs.length - 1];
    if (table !== null && last?.table?.key === table.key) {
      last.parts.push({ part, at });
      return;
    }
    runs.push({ table, parts: [{ part, at }] });
  });
  return runs;
}

interface PassageProps {
  readonly passage: DocPassage;
  readonly renderAfter: ((passage: DocPassage) => ReactNode) | undefined;
  readonly selected: ((passage: DocPassage) => boolean) | undefined;
}

function Passage({ passage, renderAfter, selected }: PassageProps) {
  return (
    <>
      <div
        className={cx(
          "blk",
          passage.changed && "changed",
          selected?.(passage) === true && classes.sel,
        )}
        data-lines={
          passage.first > 0 ? `${passage.first}-${passage.last}` : undefined
        }
        dangerouslySetInnerHTML={{ __html: passage.html }}
      />
      {renderAfter?.(passage)}
    </>
  );
}

/**
 * A comment's or a note's Markdown, as the server rendered it with the same
 * renderer a document uses, raw HTML off. The wrapper has class `md`, which
 * app.css styles for lists, code and links, and draws nothing of its own.
 */
export function Markup({ html }: { readonly html: string }) {
  return <div className="md" dangerouslySetInnerHTML={{ __html: html }} />;
}
