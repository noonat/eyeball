import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, within } from "storybook/test";
import type { Comment, DocPart, DocPassage } from "../api/types";
import { CommentGroup } from "./CommentList";
import { Composer } from "./Composer";
import { DocumentBody } from "./DocumentBody";

// The passages below are written by hand, in the markup a table row takes: a
// one-row table with the colgroup of the whole table, so a row's columns line
// up with the rows around it. A later iteration draws the same stories from
// the server's own output and deletes this markup.

const path = "stock.md";
const widths = [40, 20, 40];

/** A table passage: the colgroup, then a thead or a tbody holding one row. */
function table(
  isHead: boolean,
  cells: readonly string[],
  aligns: readonly (string | undefined)[] = [],
  columns: readonly number[] = widths,
): string {
  const tag = isHead ? "th" : "td";
  const cols = columns.map((w) => `<col width="${w}%">`).join("");
  const tr = cells
    .map((cell, i) => {
      const align = aligns[i];
      return `<${tag}${align === undefined ? "" : ` align="${align}"`}>${cell}</${tag}>`;
    })
    .join("");
  const section = isHead ? "thead" : "tbody";
  return `<table><colgroup>${cols}</colgroup><${section}><tr>${tr}</tr></${section}></table>`;
}

interface Row {
  readonly cells: readonly string[];
  readonly aligns?: readonly (string | undefined)[];
  readonly columns?: readonly number[];
}

function head(line: number, r: Row, changed = false): DocPassage {
  return {
    html: table(true, r.cells, r.aligns, r.columns),
    first: line,
    last: line,
    changed,
    thread: null,
  };
}

/** A row that is the same on both sides. */
function row(line: number, r: Row): DocPassage {
  return {
    html: table(false, r.cells, r.aligns, r.columns),
    first: line,
    last: line,
    changed: false,
    thread: null,
  };
}

/** A row whose words changed, marked in place. */
function marked(line: number, r: Row): DocPassage {
  return { ...row(line, r), changed: true };
}

/** A row that is new, or that replaced a row of another shape, tinted whole. */
function added(line: number, r: Row, struck = ""): DocPassage {
  return {
    html: `${struck}<ins class="whole">${table(false, r.cells, r.aligns, r.columns)}</ins>`,
    first: line,
    last: line,
    changed: true,
    thread: null,
  };
}

/** A row the change removed: struck text, no range and no comment. */
function removed(text: string): DocPassage {
  return {
    html: `<del class="old">${text}</del>`,
    first: 0,
    last: 0,
    changed: true,
    thread: null,
  };
}

function old(text: string): string {
  return `<del class="old">${text}</del>`;
}

function mark(was: string, now: string): string {
  return `<del>${was}</del><ins>${now}</ins>`;
}

function passages(...list: DocPassage[]): DocPart[] {
  return list.map((passage) => ({ passage, fold: null }));
}

function fold(...list: DocPassage[]): DocPart {
  return { passage: null, fold: list };
}

const header: Row = { cells: ["Item", "Qty", "Note"] };
const bolts: Row = { cells: ["Bolts", "40", "M6, zinc plated"] };
const nuts: Row = { cells: ["Nuts", "12", "Loose"] };
const washers: Row = { cells: ["Washers", "300", "Flat"] };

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

/** One cell changed: the rule is beside that row, and its words are marked. */
export const CellChanged: Story = {
  args: {
    path,
    passages: passages(
      head(3, header),
      row(5, bolts),
      marked(6, { cells: ["Nuts", mark("12", "18"), "Loose"] }),
      row(7, washers),
      row(8, {
        cells: [
          "Hex",
          "4294967296000",
          "ABCDEFGHIJKLMNOPQRSTUVWXYZ-0123456789",
        ],
      }),
    ),
  },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, 5);
  },
};

/** A row added is one tinted row. */
export const RowAdded: Story = {
  args: {
    path,
    passages: passages(
      head(3, header),
      row(5, bolts),
      added(6, { cells: ["Screws", "80", "Wood, countersunk"] }),
      row(7, nuts),
    ),
  },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, 4);
  },
};

/** A row removed is one struck line where it was. It takes no comment. */
export const RowRemoved: Story = {
  args: {
    path,
    passages: passages(
      head(3, header),
      row(5, bolts),
      removed("Nuts 12 Loose"),
      row(6, washers),
    ),
  },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, 3);
  },
};

/** A header cell changed: the rule is beside the header row only. */
export const HeaderChanged: Story = {
  args: {
    path,
    passages: passages(
      head(3, { cells: ["Item", mark("Qty", "Count"), "Note"] }, true),
      row(5, bolts),
      row(6, nuts),
    ),
  },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, 3);
  },
};

const right = [undefined, "right", undefined] as const;

/** Alignment changed: a rule beside every row, and no word marked. */
export const AlignmentChanged: Story = {
  args: {
    path,
    passages: passages(
      { ...head(3, { ...header, aligns: right }), changed: true },
      { ...row(5, { ...bolts, aligns: right }), changed: true },
      { ...row(6, { ...nuts, aligns: right }), changed: true },
      { ...row(7, { ...washers, aligns: right }), changed: true },
    ),
  },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, 4);
  },
};

const four = [30, 15, 30, 25];

/**
 * A column added: every row is a rewrite, its old cells struck above it and the
 * new row tinted whole.
 */
export const ColumnAdded: Story = {
  args: {
    path,
    passages: passages(
      {
        html: `${old("Item Qty Note")}<ins class="whole">${table(true, ["Item", "Qty", "Note", "Bin"], [], four)}</ins>`,
        first: 3,
        last: 3,
        changed: true,
        thread: null,
      },
      added(
        5,
        { cells: ["Bolts", "40", "M6, zinc plated", "A1"], columns: four },
        old("Bolts 40 M6, zinc plated"),
      ),
      added(
        6,
        { cells: ["Nuts", "12", "Loose", "A2"], columns: four },
        old("Nuts 12 Loose"),
      ),
    ),
  },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, 3);
  },
};

/** Four rows added in a run: tinted rows stack as one block. */
export const StackedRows: Story = {
  args: {
    path,
    passages: passages(
      head(3, header),
      row(5, bolts),
      added(6, { cells: ["Screws", "80", "Wood, countersunk"] }),
      added(7, { cells: ["Anchors", "16", "Masonry"] }),
      added(8, { cells: ["Rivets", "500", "Blind, 4 mm"] }),
      added(9, { cells: ["Pins", "90", "Cotter"] }),
      row(10, nuts),
    ),
  },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, 7);
  },
};

const parts = (): DocPart[] => [
  { passage: head(3, header), fold: null },
  fold(
    row(5, { cells: ["Bolts", "40", "M6"] }),
    row(6, { cells: ["Nuts", "12", "Loose"] }),
    row(7, { cells: ["Washers", "300", "Flat"] }),
  ),
  { passage: row(8, { cells: ["Screws", "80", "Wood"] }), fold: null },
  {
    passage: marked(9, { cells: ["Anchors", mark("16", "24"), "Masonry"] }),
    fold: null,
  },
  { passage: row(10, { cells: ["Rivets", "500", "Blind"] }), fold: null },
  fold(
    row(11, { cells: ["Pins", "90", "Cotter"] }),
    row(12, { cells: ["Clips", "70", "Spring"] }),
    row(13, { cells: ["Nails", "900", "Common"] }),
    row(14, { cells: ["Tacks", "400", "Upholstery"] }),
  ),
];

/** A long table folded to its changed row, with its header above. */
export const FoldedToOneRow: Story = {
  args: { path, passages: parts() },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, 4);
  },
};

/** The same table with its folds opened: the rows join up as one table. */
export const OpenedFold: Story = {
  args: { path, passages: parts() },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    for (const summary of canvas.getAllByText(/unchanged passages/)) {
      await userEvent.click(summary);
    }
    await lineUp(canvasElement, 11);
  },
};

const said: Comment = {
  id: "c1",
  href: "",
  where: "stock.md:6",
  quoted: "| Nuts | 12 | Loose |",
  body: "Is 12 the count after the delivery?",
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
    passages: passages(
      head(3, header),
      row(5, bolts),
      row(6, nuts),
      row(7, washers),
      row(8, { cells: ["Screws", "80", "Wood"] }),
    ),
    renderAfter: (passage: DocPassage) => {
      if (passage.first === 6) {
        return <CommentGroup id="thread-6" comments={[said]} />;
      }
      if (passage.first === 7) {
        return (
          <Composer
            at={{ level: "passage", path, first: 7, last: 7 }}
            id="composer-7"
            late={false}
          />
        );
      }
      return null;
    },
  },
  play: async ({ canvasElement }) => {
    await lineUp(canvasElement, 5);
  },
};
