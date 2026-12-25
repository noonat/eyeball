import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, within } from "storybook/test";
import type { Comment, DocPart, DocPassage, Review } from "../api/types";
import { reviewDoc, reviewDocWhole } from "../fixtures";
import { must } from "../stories/must";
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
