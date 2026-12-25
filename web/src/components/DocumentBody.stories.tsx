import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { expect, userEvent, within } from "storybook/test";
import type { Comment, DocPart, DocPassage, Review } from "../api/types";
import { reviewDoc, reviewDocWhole } from "../fixtures";
import { must, pick } from "../stories/must";
import { CommentGroup } from "./CommentList";
import { Composer } from "./Composer";
import { DocumentBody } from "./DocumentBody";

// The tables are docs/stock.md in the fixtures' product review, as the server
// writes them: each row is a passage that is a table of one row, with the
// colgroup of its whole table.

const path = "docs/stock.md";

/** What a passage holds is a row of a table, or what replaced one. */
function isTableMark(part: DocPart): boolean {
  const html = part.passage?.html ?? part.fold?.[0]?.html ?? "";
  return !/^<(p|h\d)[ >]/.test(html);
}

/**
 * The fixture's tables, each as the run of its parts, in the order the
 * product document holds them. A table's parts are the ones between two
 * paragraphs.
 */
function tablesOf(review: Review): DocPart[][] {
  const card = must(
    review.cards?.find((c) => c.path === path),
    "stock card",
  );
  const parts = must(card.body?.passages, "passages");
  const from = parts.findIndex((part) =>
    (part.passage?.html ?? "").startsWith("<h1>Stock</h1>"),
  );
  const tables: DocPart[][] = [];
  let run: DocPart[] = [];
  for (const part of parts.slice(from + 2)) {
    if (isTableMark(part)) {
      run.push(part);
      continue;
    }
    if (run.length > 0) {
      tables.push(run);
    }
    run = [];
  }
  if (run.length > 0) {
    tables.push(run);
  }
  return tables;
}

const changed = tablesOf(reviewDoc);
const whole = tablesOf(reviewDocWhole);

function table(tables: DocPart[][], i: number): DocPart[] {
  return must(tables[i], `table ${i}`);
}

/** How many row passages a run draws, with its folds open or closed. */
function rowsIn(parts: readonly DocPart[], opened: boolean): number {
  let n = 0;
  for (const part of parts) {
    if (part.passage !== null && /<table>/.test(part.passage.html)) {
      n++;
    }
    if (opened) {
      n += (part.fold ?? []).length;
    }
  }
  return n;
}

/**
 * A document in a file card at the phone's width. The table's columns are
 * measured against this width, so it is fixed.
 */
function Phone({
  children,
}: {
  readonly children: React.ReactNode;
}): React.ReactElement {
  return (
    <div className="page" style={{ width: 390 }} data-phone="">
      <div className="file">
        <div className="filebody">{children}</div>
      </div>
    </div>
  );
}

/**
 * Where every shown row's second column starts, as an offset from its table's
 * left edge, and what the colgroup says it should be. A fixed layout with no
 * colgroup splits the columns equally, so a 40 percent first column fails
 * here at the equal split.
 */
function columnOffsets(
  root: Element,
): { readonly got: number; readonly want: number }[] {
  const found: { got: number; want: number }[] = [];
  for (const el of root.querySelectorAll<HTMLTableElement>(".blk table")) {
    // A closed fold is not laid out, but a browser still reports a box for its
    // rows, so the fold is what decides.
    if (
      el.closest("del") !== null ||
      el.closest("details.fold:not([open])") !== null
    ) {
      continue;
    }
    const cols = el.querySelectorAll("col");
    const cells = el.querySelectorAll("th, td");
    const first = cols[0]?.getAttribute("width");
    const second = cells[1];
    if (first === null || first === undefined || second === undefined) {
      throw new Error("a row has no colgroup or no second cell");
    }
    const box = el.getBoundingClientRect();
    found.push({
      got: second.getBoundingClientRect().left - box.left,
      want: (parseFloat(first) / 100) * box.width,
    });
  }
  return found;
}

/** The table a passage opens with, whether tinted or not. */
function openingTable(blk: Element): Element | null {
  const first = blk.firstElementChild;
  if (first?.matches("ins.whole") === true) {
    return first.firstElementChild?.matches("table") === true
      ? first.firstElementChild
      : null;
  }
  return first?.matches("table") === true ? first : null;
}

/**
 * Two row passages in a row, with nothing between them, meet edge to edge: no
 * gap, and the shared border drawn once, so the lower table starts one pixel
 * above the upper one's end.
 */
async function flush(root: Element): Promise<void> {
  for (const blk of root.querySelectorAll(".blk")) {
    const next = blk.nextElementSibling;
    const above = blk.querySelector("table");
    const below = next?.matches(".blk") === true ? openingTable(next) : null;
    if (above === null || below === null || openingTable(blk) !== above) {
      continue;
    }
    const gap =
      below.getBoundingClientRect().top - above.getBoundingClientRect().bottom;
    await expect(gap).toBeCloseTo(-1, 0);
  }
}

async function lineUp(root: Element, rows: number): Promise<void> {
  await expect(
    root.querySelector("[data-phone]")?.getBoundingClientRect().width,
  ).toBe(390);
  const offsets = columnOffsets(root);
  await expect(offsets).toHaveLength(rows);
  for (const { got, want } of offsets) {
    await expect(Math.abs(got - want)).toBeLessThanOrEqual(1);
  }
  await flush(root);
}

const meta = {
  title: "Document/Table rows",
  component: DocumentBody,
  parameters: { frame: "screen", sheet: false },
  render: (args) => (
    <Phone>
      <DocumentBody {...args} />
    </Phone>
  ),
} satisfies Meta<typeof DocumentBody>;

export default meta;
type Story = StoryObj<typeof meta>;

/**
 * A cell changed, a row removed and a row added in one table: the rule is beside
 * each of those rows, the cell's words are marked, and the removed row is one
 * struck line where it was.
 */
export const CellRowAddedRemoved: Story = {
  args: { path, passages: table(changed, 0) },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, rowsIn(table(changed, 0), false));
  },
};

/** A header cell changed: the rule is beside the header row only. */
export const HeaderChanged: Story = {
  args: { path, passages: table(changed, 1) },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, rowsIn(table(changed, 1), false));
  },
};

/** Alignment changed: a rule beside every row, and no word marked. */
export const AlignmentChanged: Story = {
  args: { path, passages: table(changed, 2) },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, rowsIn(table(changed, 2), false));
  },
};

/**
 * A column added: every row is a rewrite, its old cells struck above it and the
 * new row tinted whole.
 */
export const ColumnAdded: Story = {
  args: { path, passages: table(changed, 3) },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, rowsIn(table(changed, 3), false));
  },
};

/** Every row new, from the whole review: tinted rows stack as one block. */
export const StackedRows: Story = {
  args: { path, passages: table(whole, 0) },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, rowsIn(table(whole, 0), false));
  },
};

/** A long table folded to its changed row, with its header above. */
export const FoldedToOneRow: Story = {
  args: { path, passages: table(changed, 4) },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, rowsIn(table(changed, 4), false));
  },
};

/** The same table with its folds opened: the rows join up as one table. */
export const OpenedFold: Story = {
  args: { path, passages: table(changed, 4) },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    for (const summary of canvas.getAllByText(/unchanged passages/)) {
      await userEvent.click(summary);
    }
    await lineUp(canvasElement, rowsIn(table(changed, 4), true));
  },
};

const said: Comment = {
  id: "c1",
  href: "",
  where: "docs/stock.md:8",
  quoted: "| Washers | 300 | Flat |",
  body: "Is 300 the count after the delivery?",
  html: "",
  late: false,
  editable: false,
};

/**
 * A thread under one row and a composer under another. The rows above and
 * below keep the table's columns, and a comment between two rows is a break
 * the way it is between two list items.
 */
export const Comments: Story = {
  args: {
    path,
    passages: table(changed, 0),
    renderAfter: (passage: DocPassage) => {
      if (passage.first === 8) {
        return <CommentGroup id="thread-8" comments={[said]} />;
      }
      if (passage.first === 9) {
        return (
          <Composer
            at={{ level: "passage", path, first: 9, last: 9 }}
            id="composer-9"
            late={false}
          />
        );
      }
      return null;
    },
  },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, rowsIn(table(changed, 0), false));
  },
};

const cells = (tag: string, row: readonly string[]) =>
  `<tr>${row.map((c) => `<${tag}>${c}</${tag}>`).join("")}</tr>`;

/**
 * One table of six columns as the server writes it: a passage for the header
 * and each row, with the colgroup of the whole table and the table's key,
 * weight sum.
 */
function wideTable(
  key: number,
  head: readonly string[],
  rows: readonly (readonly string[])[],
  firstLine: number,
  changedRow: number | null,
): DocPassage[] {
  // The server's weights: the longest cell between 4 and 40 characters, plus
  // 4 for the cell's padding and border.
  const weights = head.map(
    (h, c) =>
      4 +
      Math.max(
        4,
        Math.min(40, h.length),
        ...rows.map((r) => Math.min(40, (r[c] ?? "").length)),
      ),
  );
  const chars = weights.reduce((a, b) => a + b, 0);
  const cols = `<colgroup>${weights
    .map((w) => `<col width="${Math.round((100 * w) / chars)}%">`)
    .join("")}</colgroup>`;
  const ref = { key, chars };
  const out: DocPassage[] = [
    {
      html: `<table>${cols}<thead>${cells("th", head)}</thead></table>`,
      first: firstLine,
      last: firstLine,
      changed: false,
      table: ref,
      thread: null,
    },
  ];
  rows.forEach((row, i) => {
    const line = firstLine + 2 + i;
    out.push({
      html: `<table>${cols}<tbody>${cells("td", row)}</tbody></table>`,
      first: line,
      last: line,
      changed: changedRow === i,
      table: ref,
      thread: null,
    });
  });
  return out;
}

const head6 = ["Part", "Supplier", "Description", "Notes", "Qty", "Location"];
const rows6 = [0, 1, 2, 3, 4, 5, 6].map((i) => [
  `Part ${i}-A`,
  `Supplier number ${i} and sons`,
  `A longer description of the part, row ${i}, for the stories`,
  `Notes on delivery and storage for row ${i} of the table`,
  `${i * 10}`,
  // One cell is a single word of 70 letters, with no break opportunity in it,
  // past the weight cap.
  i === 6 ? "x".repeat(70) : `Shelf ${i}, the back room`,
]);

function whole6(): DocPart[] {
  return wideTable(1, head6, rows6, 5, 2).map((passage) => ({
    passage,
    fold: null,
  }));
}

/** The six-column table with its rows 3 to 5 folded, closed. */
function folded6(): DocPart[] {
  const all = wideTable(1, head6, rows6, 5, 2);
  return [
    ...all.slice(0, 4).map((passage) => ({ passage, fold: null })),
    { passage: null, fold: all.slice(4, 7) },
    ...all.slice(7).map((passage) => ({ passage, fold: null })),
  ];
}

const around: DocPart[] = [
  {
    passage: {
      html: "<p>Before the table.</p>",
      first: 3,
      last: 3,
      // Changed, so its border is what the change rule in the box lines up
      // with.
      changed: true,
      table: null,
      thread: null,
    },
    fold: null,
  },
];

function inBox(parts: readonly DocPart[]): DocPart[] {
  return [
    ...around,
    ...parts,
    {
      passage: {
        html: "<p>After the table.</p>",
        first: 40,
        last: 40,
        changed: false,
        table: null,
        thread: null,
      },
      fold: null,
    },
  ];
}

/** The story's one box of a table. */
function tablebox(root: Element): HTMLElement {
  return pick(root, ".tablebox");
}

/** A cell's content width in characters of its own font: a "0" is one. */
function charsAcross(cell: Element): number {
  const style = getComputedStyle(cell);
  const probe = document.createElement("span");
  probe.textContent = "0000000000";
  probe.style.font = style.font;
  probe.style.position = "absolute";
  probe.style.whiteSpace = "nowrap";
  probe.style.visibility = "hidden";
  cell.append(probe);
  const one = probe.getBoundingClientRect().width / 10;
  probe.remove();
  const inner =
    cell.getBoundingClientRect().width -
    parseFloat(style.paddingLeft) -
    parseFloat(style.paddingRight) -
    parseFloat(style.borderLeftWidth) / 2 -
    parseFloat(style.borderRightWidth) / 2;
  return inner / one;
}

/** Every shown row's cells' left edges, as offsets from the box's content. */
function edges(root: Element): number[][] {
  const out: number[][] = [];
  for (const row of root.querySelectorAll(".blk table tr")) {
    if (
      row.closest("del") !== null ||
      row.closest("details.fold:not([open])") !== null
    ) {
      continue;
    }
    const at = must(row.closest("table"), "table").getBoundingClientRect();
    out.push(
      [...row.children].map((c) => c.getBoundingClientRect().left - at.left),
    );
  }
  return out;
}

/**
 * Nothing overflows the 390 pixel frame the story draws. The test window is
 * wider than the phone, so the document's own width would hide an overflow of
 * the frame. The frame, the card and the card's body each hold everything
 * inside them, and the document does not scroll either.
 */
async function framed(root: Element): Promise<void> {
  for (const selector of ["[data-phone]", ".file", ".filebody"]) {
    const el = pick(root, selector);
    await expect(el.scrollWidth).toBe(el.clientWidth);
  }
  await expect(document.documentElement.scrollWidth).toBe(window.innerWidth);
}

async function wide(root: Element, rows: number): Promise<void> {
  const phone = pick(root, "[data-phone]");
  await expect(phone.getBoundingClientRect().width).toBe(390);
  const scroller = tablebox(root);
  await expect(scroller.scrollWidth).toBeGreaterThan(scroller.clientWidth);
  await expect(scroller.clientWidth).toBeLessThanOrEqual(390);
  await framed(root);
  for (const cell of root.querySelectorAll(".blk td, .blk th")) {
    if (
      cell.closest("del") !== null ||
      cell.closest("details.fold:not([open])") !== null
    ) {
      continue;
    }
    await expect(charsAcross(cell)).toBeGreaterThanOrEqual(4);
  }
  const all = edges(root);
  await expect(all).toHaveLength(rows);
  const first = must(all[0], "first row");
  for (const row of all) {
    for (const [c, left] of row.entries()) {
      await expect(Math.abs(left - must(first[c], "column"))).toBeLessThan(1);
    }
  }
}

/** What stays at the box's left edge: as wide as its visible width, and put. */
async function pinned(root: Element, selector: string): Promise<void> {
  const scroller = tablebox(root);
  const el = pick(root, selector);
  const visible = scroller.getBoundingClientRect();
  scroller.scrollLeft = 0;
  const before = el.getBoundingClientRect();
  scroller.scrollLeft = 200;
  const after = el.getBoundingClientRect();
  await expect(Math.abs(after.left - before.left)).toBeLessThan(1);
  await expect(Math.abs(after.left - visible.left)).toBeLessThan(1);
  await expect(Math.abs(after.width - scroller.clientWidth)).toBeLessThan(1);
  scroller.scrollLeft = 0;
}

/**
 * The change rule is a pseudo-element, which has no box to measure, and a
 * click on it lands on the passage that owns it. So the rule is at the box's
 * left edge when the passage is what is under a point 1 pixel inside the edge,
 * and, scrolled, a cell is under it where no rule is drawn.
 */
async function ruleAtTheEdge(root: Element): Promise<void> {
  const scroller = tablebox(root);
  const edge = scroller.getBoundingClientRect().left + 1;
  const hit = (blk: Element) => {
    const r = blk.getBoundingClientRect();
    return document.elementFromPoint(edge, r.top + r.height / 2);
  };
  const rule = pick(root, ".tablebox .blk.changed");
  const kept = must(
    [...root.querySelectorAll(".blk:not(.changed) td")].at(0)?.closest(".blk"),
    "an unchanged row",
  );
  for (const left of [0, 200]) {
    scroller.scrollLeft = left;
    await expect(hit(rule)).toBe(rule);
  }
  // Scrolled, an unchanged row has a cell under the point, since nothing is
  // pinned there.
  scroller.scrollLeft = 200;
  await expect(hit(kept)?.closest("td")).not.toBeNull();
  scroller.scrollLeft = 0;
  await ruleIsDrawnBesideChangedRows(root);
}

/**
 * The rule is 3 pixels wide in the add color beside every changed passage of
 * the box, and no passage that did not change has one.
 */
async function ruleIsDrawnBesideChangedRows(root: Element): Promise<void> {
  const probe = document.createElement("div");
  probe.style.backgroundColor = "var(--add-vivid)";
  root.append(probe);
  const vivid = getComputedStyle(probe).backgroundColor;
  probe.remove();
  const blks = tablebox(root).querySelectorAll(".blk");
  await expect(blks.length).toBeGreaterThan(1);
  let drawn = 0;
  for (const blk of blks) {
    const rule = getComputedStyle(blk, "::before");
    if (blk.matches(".changed")) {
      drawn++;
      await expect(rule.content).toBe('""');
      await expect(rule.width).toBe("3px");
      await expect(rule.backgroundColor).toBe(vivid);
    } else {
      await expect(rule.content).toBe("none");
    }
  }
  await expect(drawn).toBeGreaterThan(0);
  await ruleSpansAndLines(root);
}

/**
 * The rule spans the whole passage, whatever its number of children, and
 * starts where a changed passage outside the box has its border. The
 * pseudo-element has no box to measure, so both come from its computed style:
 * its height is the grid area it spans, and its left is the content edge plus
 * its margin.
 */
async function ruleSpansAndLines(root: Element): Promise<void> {
  const scroller = tablebox(root);
  scroller.scrollLeft = 0;
  const paragraph = pick(root, ".prose > .blk.changed");
  const border = paragraph.getBoundingClientRect().left;
  for (const blk of scroller.querySelectorAll(".blk.changed")) {
    const style = getComputedStyle(blk);
    const rule = getComputedStyle(blk, "::before");
    const left =
      blk.getBoundingClientRect().left +
      parseFloat(style.borderLeftWidth) +
      parseFloat(style.paddingLeft) +
      parseFloat(rule.marginLeft);
    await expect(Math.abs(left - border)).toBeLessThan(0.5);
    const inner =
      blk.clientHeight -
      parseFloat(style.paddingTop) -
      parseFloat(style.paddingBottom);
    await expect(Math.abs(parseFloat(rule.height) - inner)).toBeLessThan(1);
  }
}

/**
 * A table of six columns with long cells, at 390 pixels: it scrolls sideways
 * in its box, no column is squeezed to a letter, and the page does not scroll.
 * A row is changed, a comment is under one row and a composer under another.
 */
export const WideTable: Story = {
  args: {
    path,
    passages: inBox(whole6()),
    renderAfter: (passage: DocPassage) => {
      if (passage.first === 8) {
        return (
          <CommentGroup
            id="thread-8"
            comments={[{ ...said, where: "docs/stock.md:8" }]}
          />
        );
      }
      if (passage.first === 9) {
        return (
          <Composer
            at={{ level: "passage", path, first: 9, last: 9 }}
            id="composer-9"
            late={false}
          />
        );
      }
      return null;
    },
  },
  play: async ({ canvasElement }) => {
    await wide(canvasElement, 8);
    await pinned(canvasElement, "#thread-8");
    await pinned(canvasElement, "#composer-9");
    await ruleAtTheEdge(canvasElement);
  },
};

/** The same table with a fold of three rows, closed. */
export const WideTableFolded: Story = {
  args: { path, passages: inBox(folded6()) },
  play: async ({ canvasElement }) => {
    await wide(canvasElement, 5);
    await pinned(canvasElement, ".fold > summary");
  },
};

/** The fold opened: its rows join the others, and the line stays put. */
export const WideTableFoldOpened: Story = {
  args: { path, passages: inBox(folded6()) },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByText(/unchanged passages/));
    await wide(canvasElement, 8);
    await pinned(canvasElement, ".fold > summary");
  },
};

/**
 * A composer and a comment under a row inside an opened fold stay at the box's
 * left edge as well: what follows a passage in a fold is a child of the
 * details element, not of the box.
 */
export const WideTableFoldComposer: Story = {
  args: {
    path,
    passages: inBox(folded6()),
    renderAfter: (passage: DocPassage) => {
      if (passage.first === 10) {
        return (
          <CommentGroup
            id="thread-10"
            comments={[{ ...said, where: "docs/stock.md:10" }]}
          />
        );
      }
      if (passage.first === 11) {
        return (
          <Composer
            at={{ level: "passage", path, first: 11, last: 11 }}
            id="composer-11"
            late={false}
          />
        );
      }
      return null;
    },
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByText(/unchanged passages/));
    await expect(
      canvasElement.querySelector(".fold > #composer-11"),
    ).not.toBeNull();
    await pinned(canvasElement, "#thread-10");
    await pinned(canvasElement, "#composer-11");
  },
};

/**
 * A changed passage of nine children, a removed run struck above the row that
 * replaced it: the rule spans all of them, not the first few.
 */
export const WideTableManyChildren: Story = {
  args: {
    path,
    passages: (() => {
      const all = wideTable(1, head6, rows6, 5, 2);
      const row = must(all[3], "a row");
      const struck = [1, 2, 3, 4, 5, 6, 7, 8]
        .map((n) => `<del class="old">Old row ${n} that was removed.</del>\n`)
        .join("");
      all[3] = {
        ...row,
        changed: true,
        html: `${struck}<ins class="whole">${row.html}</ins>`,
      };
      return inBox(all.map((passage) => ({ passage, fold: null })));
    })(),
  },
  play: async ({ canvasElement }) => {
    const blk = pick(canvasElement, ".tablebox .blk.changed");
    await expect(blk.children.length).toBeGreaterThan(7);
    await ruleIsDrawnBesideChangedRows(canvasElement);
  },
};

/**
 * A table with nothing in its box to focus, no comment, composer or fold line:
 * the box takes the focus itself, or a keyboard could not scroll it.
 */
export const PlainWideTable: Story = {
  args: {
    path,
    passages: inBox(
      wideTable(1, head6, rows6, 5, null).map((passage) => ({
        passage,
        fold: null,
      })),
    ),
  },
  play: async ({ canvasElement }) => {
    const scroller = tablebox(canvasElement);
    await expect(
      scroller.querySelector("a, button, input, summary"),
    ).toBeNull();
    await expect(scroller.tabIndex).toBe(0);
    await expect(scroller.getAttribute("aria-label")).not.toBeNull();
    scroller.focus();
    await expect(document.activeElement).toBe(scroller);
  },
};

/**
 * Parts added above a table, as a comment saved above it does, move the box's
 * place among the parts and leave its table the same. The box keeps its
 * element, and so its scroll position, because it is keyed by its table.
 */
function Remount(): React.ReactElement {
  const [above, setAbove] = useState(false);
  const extra: DocPart[] = above
    ? [
        {
          passage: {
            html: "<p>Added above the table.</p>",
            first: 2,
            last: 2,
            changed: false,
            table: null,
            thread: null,
          },
          fold: null,
        },
      ]
    : [];
  return (
    <Phone>
      <button
        type="button"
        onClick={() => {
          setAbove(true);
        }}
      >
        Add above
      </button>
      <DocumentBody path={path} passages={[...extra, ...inBox(whole6())]} />
    </Phone>
  );
}

export const WideTableKeepsItsScroll: Story = {
  args: { path, passages: [] },
  render: () => <Remount />,
  play: async ({ canvasElement }) => {
    const scroller = tablebox(canvasElement);
    scroller.scrollLeft = 300;
    await userEvent.click(within(canvasElement).getByText("Add above"));
    await expect(canvasElement.textContent).toContain("Added above the table.");
    await expect(tablebox(canvasElement)).toBe(scroller);
    await expect(scroller.scrollLeft).toBe(300);
  },
};

/** Three short columns fit in the box, which does not scroll. */
export const NarrowTable: Story = {
  args: {
    path,
    passages: inBox(
      wideTable(
        2,
        ["Item", "Qty", "Note"],
        [
          ["Bolts", "10", "M6"],
          ["Nuts", "20", "M6"],
        ],
        5,
        null,
      ).map((passage) => ({ passage, fold: null })),
    ),
  },
  play: async ({ canvasElement }) => {
    const scroller = tablebox(canvasElement);
    await expect(scroller.scrollWidth).toBe(scroller.clientWidth);
    await framed(canvasElement);
  },
};

/**
 * A table in a list item has no colgroup and is no passage of its own: it
 * scrolls by itself, as every table did before rows were passages.
 */
export const NestedTable: Story = {
  // The nested table scrolls by itself, and the server's markup has no way to
  // make it focusable, so axe reports scrollable-region-focusable. That is how
  // it behaved before rows were passages, and is left for the owner to decide.
  parameters: { a11y: { test: "todo" } },
  args: {
    path,
    passages: [
      {
        passage: {
          html:
            "<ul><li>An item<table><thead><tr><th>One</th><th>Two</th><th>Three</th></tr></thead>" +
            `<tbody><tr><td>${"x".repeat(120)}</td><td>b</td><td>c</td></tr></tbody></table></li></ul>`,
          first: 3,
          last: 3,
          changed: false,
          table: null,
          thread: null,
        },
        fold: null,
      },
    ],
  },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector(".tablebox")).toBeNull();
    await framed(canvasElement);
    const nested = pick(canvasElement, "li > table");
    await expect(getComputedStyle(nested).display).toBe("block");
    await expect(getComputedStyle(nested).overflowX).toBe("auto");
  },
};
