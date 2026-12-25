import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import type { Card, Comment, Review } from "../api/types";
import { pick } from "./must";
import { ReviewScreen } from "../components/ReviewScreen";
import { ScreenLoading } from "../components/ScreenLoading";
import {
  reviewAnswered,
  reviewApproved,
  reviewCode,
  reviewDeferred,
  reviewDoc,
  reviewDocRound1,
  reviewFresh,
  reviewHeld,
} from "../fixtures";

const meta = {
  title: "Review/States",
  component: ReviewScreen,
  parameters: {
    frame: "screen",
    a11y: {
      // A card's summary holds the link to the file on its own, as the
      // approved page did. See Review/Screen.
      config: {
        rules: [
          { id: "nested-interactive", selector: "summary", enabled: false },
        ],
      },
    },
  },
} satisfies Meta<typeof ReviewScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

/** A comment the app has not stored yet. It has no address and no id of its own. */
function pending(
  id: number,
  where: string,
  body: string,
  quoted = "",
): Comment {
  return {
    id: `pending-${id}`,
    href: "",
    where,
    quoted,
    body,
    html: "",
    late: false,
    editable: false,
  };
}

/** A comment on its way: the text is shown, with no actions, and says so. */
export const Sending: Story = {
  args: {
    review: reviewCode,
    ui: {
      pending: [
        {
          at: { level: "review" },
          comment: pending(
            1,
            "This review",
            "Where is the retry limit tested?",
          ),
          state: "sending",
        },
      ],
    },
  },
  play: async ({ canvasElement }) => {
    const card = pick(canvasElement, ".comment:not([id])");
    await expect(within(card).getByText("Sending…")).toBeVisible();
    // The server has not rendered it, so the text is shown as typed.
    await expect(card).toHaveTextContent("Where is the retry limit tested?");
    await expect(card.querySelector(".acts")).toBeNull();
  },
};

/**
 * A comment the server did not take. It stays where it was written, dashed and marked Not saved by the stylesheet,
 * with its text and a way to retry or delete it, and the
 * bar says the verdict would leave it behind.
 */
export const Unsent: Story = {
  args: {
    review: reviewCode,
    ui: {
      pending: [
        {
          at: { level: "line", path: "internal/upload/worker.go", line: 22 },
          comment: pending(
            2,
            "internal/upload/worker.go:22",
            "This second send ignores the context.",
            "\treturn w.send(ctx)",
          ),
          state: "unsent",
        },
      ],
    },
    bar: { unsent: 1, held: true },
  },
  play: async ({ canvasElement }) => {
    const card = pick(canvasElement, ".comment.unsent");
    const scope = within(card);
    await expect(
      scope.getByRole("button", { name: "Retry now" }),
    ).toBeVisible();
    await expect(scope.getByRole("button", { name: "Delete" })).toBeVisible();
    await expect(
      within(pick(canvasElement, ".decide")).getByText(/did not save/),
    ).toBeVisible();
  },
};

/** A composer open under a line, which has no comment yet. */
export const ComposerOnLine: Story = {
  args: {
    review: reviewCode,
    ui: {
      composer: { level: "line", path: "internal/upload/worker.go", line: 12 },
    },
  },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector(".decide")).toBeNull();
    const row = canvasElement.querySelector("tr.thread .composer");
    await expect(row).not.toBeNull();
    await expect(
      row?.querySelector(".chip[aria-pressed='true']"),
    ).toHaveTextContent("Line 12");
  },
};

/** A composer open on a removed line, which comments on the file and quotes it. */
export const ComposerOnRemovedLine: Story = {
  args: {
    review: reviewCode,
    ui: {
      composer: {
        level: "file",
        path: "internal/upload/worker.go",
        oldLine: 3,
      },
    },
  },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector(".decide")).toBeNull();
    await expect(
      canvasElement.querySelector("tr.thread .composer .anchor"),
    ).toHaveTextContent("internal/upload/worker.go, removed line 3");
  },
};

const worker = "internal/upload/worker.go";
const limits = "internal/answers/limits.go";
const removedAt = { level: "file", path: worker, oldLine: 3 } as const;
const limitsAt = { level: "file", path: limits, oldLine: 3 } as const;

/**
 * A comment stored from a removed row, in a thread under that row, on a round
 * that was decided. The comment's actions follow its own `editable` flag,
 * which the server clears once a round is decided.
 */
export const RemovedLineComment: Story = {
  args: { review: reviewAnswered },
  play: async ({ canvasElement }) => {
    await expect(pick(canvasElement, ".brief .pill.approved")).toBeVisible();
    const row = pick(canvasElement, "tr[data-old='3']");
    const thread = row.nextElementSibling;
    await expect(thread).toHaveClass("thread");
    await expect(thread).toHaveAttribute("id", "thread-3600a6e0b706-o3");
    await expect(thread).toHaveTextContent("Was three ever measured");
    await expect(thread).toHaveTextContent("removed line 3 of round 1");
    await expect(thread?.querySelector(".acts")).toBeNull();
  },
};

/** A composer open under a removed row, above the comment already there. */
export const ComposerOnRemovedLineCommented: Story = {
  args: { review: reviewAnswered, ui: { composer: limitsAt } },
  play: async ({ canvasElement }) => {
    const thread = pick(canvasElement, "tr[data-old='3'] + tr.thread");
    const body = pick(thread, ".thread-body");
    await expect(body.firstElementChild).toHaveClass("comment");
    await expect(pick(thread, ".composer")).toBeVisible();
    await expect(
      body.firstElementChild?.compareDocumentPosition(pick(thread, "textarea")),
    ).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
    await expect(body.querySelector("blockquote.quoted")).toBeNull();
  },
};

/** A comment on a removed row on its way, under that row. */
export const RemovedLineSending: Story = {
  args: {
    review: reviewCode,
    ui: {
      pending: [
        {
          at: removedAt,
          comment: pending(
            3,
            `${worker}, removed line 3`,
            "Was this send needed?",
          ),
          state: "sending",
        },
      ],
    },
  },
  play: async ({ canvasElement }) => {
    const card = pick(canvasElement, "tr[data-old='3'] + tr.thread .comment");
    await expect(within(card).getByText("Sending…")).toBeVisible();
    await expect(card.querySelector(".acts")).toBeNull();
  },
};

/** A comment on a removed row the server did not take, under that row. */
export const RemovedLineUnsent: Story = {
  args: {
    review: reviewCode,
    ui: {
      pending: [
        {
          at: removedAt,
          comment: pending(
            4,
            `${worker}, removed line 3`,
            "Was this send needed?",
          ),
          state: "unsent",
        },
      ],
    },
    bar: { unsent: 1, held: true },
  },
  play: async ({ canvasElement }) => {
    const card = pick(
      canvasElement,
      "tr[data-old='3'] + tr.thread .comment.unsent",
    );
    await expect(
      within(card).getByRole("button", { name: "Retry now" }),
    ).toBeVisible();
  },
};

/**
 * A comment sent from a removed row the card does not draw, which has no row to
 * sit under, and is listed with the file's comments instead of being lost.
 */
export const RemovedLineUnplaced: Story = {
  args: {
    review: reviewCode,
    ui: {
      pending: [
        {
          at: { level: "file", path: worker, oldLine: 99 },
          comment: pending(
            5,
            `${worker}, removed line 99`,
            "Where did this go?",
          ),
          state: "sending",
        },
      ],
    },
  },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector("tr[data-old='99']")).toBeNull();
    const card = pick(canvasElement, "#comments-6feac3716839 .comment");
    await expect(within(card).getByText("Sending…")).toBeVisible();
    // The other acting card has no such row either, and does not list it.
    await expect(
      pick(canvasElement, "#comments-69fc8c325ab6"),
    ).not.toHaveTextContent("Where did this go?");
  },
};

/**
 * A card that takes no comments with a removed-row thread in its body, which
 * the server never sends, so the scene's list id is cleared to prove the draw
 * rule. Nothing is drawn under the row, as under a line.
 */
export const RemovedLineNotActing: Story = {
  args: {
    review: {
      ...reviewAnswered,
      cards: (reviewAnswered.cards ?? []).map((card) =>
        card.path === limits && card.body !== null
          ? { ...card, body: { ...card.body, list_id: "" } }
          : card,
      ),
    },
  },
  play: async ({ canvasElement }) => {
    await expect(pick(canvasElement, "tr[data-old='3']")).toBeVisible();
    await expect(canvasElement.querySelector("tr.thread")).toBeNull();
    await expect(canvasElement).not.toHaveTextContent(
      "Was three ever measured",
    );
  },
};

/**
 * The same round's comments at the file's foot: one made against the base,
 * labeled with its removed line, and one stored before the old line was kept,
 * which says only the file. Neither is under the row, whose own comment is.
 */
export const RemovedLineAtFoot: Story = {
  args: { review: reviewAnswered },
  play: async ({ canvasElement }) => {
    const list = pick(canvasElement, "#comments-3600a6e0b706");
    const wheres = [...list.querySelectorAll(".comment .where")].map(
      (el) => el.textContent,
    );
    await expect(wheres).toEqual([
      `${limits}, removed line 3 of the base`,
      limits,
    ]);
    await expect(list.querySelector("tr.thread")).toBeNull();
  },
};

const product = "docs/product.md";

/**
 * A review with the comments of one card moved from its threads into the
 * file's list, as a review that takes no comments draws them, so the same
 * cards sit away from their text.
 */
function inList(review: Review, path: string): Review {
  const move = (card: Card): Card => {
    if (card.path !== path || card.body === null) {
      return card;
    }
    const threads = [
      ...(card.body.threads ?? []),
      ...(card.body.passages ?? []).map((part) => part.passage?.thread),
    ];
    const comments = threads.flatMap((thread) => thread?.comments ?? []);
    return {
      ...card,
      body: { ...card.body, list_id: "", comments, threads: null },
    };
  };
  return { ...review, cards: (review.cards ?? []).map(move) };
}

/** The quote a card inside the root draws, if any. */
const quoteIn = (root: HTMLElement): HTMLElement | null =>
  root.querySelector<HTMLElement>("blockquote.quoted");

/** A comment under its line leaves out the quote, since the line is above it. */
export const QuoteUnderLine: Story = {
  args: { review: reviewCode },
  play: async ({ canvasElement }) => {
    const thread = pick(canvasElement, "tr.thread");
    await expect(thread).toHaveTextContent("internal/upload/worker.go:");
    await expect(thread).not.toHaveTextContent("if err := w.send(ctx)");
    await expect(quoteIn(thread)).toBeNull();
    await expect(thread.querySelector("button.more")).toBeNull();
  },
};

/** A comment under its passage leaves out the quote as well. */
export const QuoteUnderPassage: Story = {
  args: { review: reviewDoc },
  play: async ({ canvasElement }) => {
    const group = pick(canvasElement, "#thread-5daa9283a671-p7-7");
    await expect(group).toHaveTextContent("Name the control here.");
    await expect(group).toHaveTextContent("docs/product.md:7");
    await expect(quoteIn(group)).toBeNull();
  },
};

/** The same line comment in the file's list, away from its line, keeps the quote. */
export const QuoteInListLine: Story = {
  args: { review: inList(reviewCode, worker) },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector("tr.thread")).toBeNull();
    const card = pick(canvasElement, ".comment:has(blockquote.quoted)");
    await expect(pick(card, "blockquote.quoted")).toHaveTextContent(
      "if err := w.send(ctx); err == nil {",
    );
    await expect(card.querySelector("button.more")).toBeNull();
  },
};

/** The same passage comment in the file's list keeps the quote. */
export const QuoteInListPassage: Story = {
  args: { review: inList(reviewDoc, product) },
  play: async ({ canvasElement }) => {
    const card = pick(canvasElement, ".comment:has(blockquote.quoted)");
    await expect(card).toHaveTextContent("Name the control here.");
    await expect(pick(card, "blockquote.quoted")).toHaveTextContent(
      "From a hunk to the whole file",
    );
  },
};

const longQuote = [
  "## Open questions",
  "",
  "- Which base does the control offer first, the last decided round or the",
  "  branch point? The two differ whenever a round was abandoned.",
  "- Does a comment on a passage that moved keep its place, or does it fall to",
  "  the file's list with the other comments that lost their lines?",
  "- What does the agent print for a quote that is a table row, where the",
  "  pipes are the only structure the line has?",
].join("\n");

/** A closed round whose first comment quotes a passage of eight lines. */
const closedLong: Review = {
  ...reviewDocRound1,
  comments: (reviewDocRound1.comments ?? []).map((comment) =>
    comment.id === "2" ? { ...comment, quoted: longQuote } : comment,
  ),
};

/** The line height the quote's text is laid out at. */
function lineHeight(text: HTMLElement): number {
  return Number.parseFloat(getComputedStyle(text).lineHeight);
}

/**
 * A long quote in a closed round's Comments, where the card is away from its
 * text. It is cut to three lines and has a button for the rest.
 */
export const QuoteCut: Story = {
  args: { review: closedLong },
  play: async ({ canvasElement }) => {
    const quote = pick(canvasElement, "blockquote.quoted");
    const text = pick(quote, ".text");
    const line = lineHeight(text);
    await expect(Number.isFinite(line)).toBe(true);
    // Three line heights, so line four is not painted.
    await expect(Math.abs(text.clientHeight - 3 * line)).toBeLessThan(1.5);
    await expect(text.scrollHeight).toBeGreaterThan(text.clientHeight);
    const button = within(quote).getByRole("button", { name: "Show more" });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  },
};

/** The same quote opened: the button stays, reads Show less and closes it. */
export const QuoteOpened: Story = {
  args: { review: closedLong },
  play: async ({ canvasElement }) => {
    const quote = pick(canvasElement, "blockquote.quoted");
    const text = pick(quote, ".text");
    await userEvent.click(
      within(quote).getByRole("button", { name: "Show more" }),
    );
    const button = within(quote).getByRole("button", { name: "Show less" });
    await expect(button).toHaveAttribute("aria-expanded", "true");
    await expect(text.clientHeight).toBeGreaterThan(5 * lineHeight(text));
    await expect(text.scrollHeight).toBeLessThanOrEqual(text.clientHeight);
    await userEvent.click(button);
    await expect(
      within(quote).getByRole("button", { name: "Show more" }),
    ).toHaveAttribute("aria-expanded", "false");
    await expect(text.clientHeight).toBeLessThan(4 * lineHeight(text));
  },
};

/** A short quote in a closed round is shown whole, with no button. */
export const QuoteShort: Story = {
  args: { review: reviewDocRound1 },
  play: async ({ canvasElement }) => {
    const quote = pick(canvasElement, "blockquote.quoted");
    await expect(quote).toHaveTextContent("Open questions");
    await expect(quote.querySelector("button")).toBeNull();
  },
};

/**
 * A quote that fits three lines, and then does not once the box narrows, as a
 * phone turned on its side rewraps it. The button appears with no new render.
 */
export const QuoteRewrapped: Story = {
  args: {
    review: {
      ...reviewDocRound1,
      comments: (reviewDocRound1.comments ?? []).map((comment) =>
        comment.id === "2"
          ? {
              ...comment,
              quoted:
                "Which base does the control offer first, the last round or the branch point?",
            }
          : comment,
      ),
    },
  },
  play: async ({ canvasElement }) => {
    const quote = pick(canvasElement, "blockquote.quoted");
    await expect(quote.querySelector("button")).toBeNull();
    const card = pick(canvasElement, ".comment:has(blockquote.quoted)");
    card.style.width = "140px";
    await waitFor(async () => {
      await expect(
        within(quote).getByRole("button", { name: "Show more" }),
      ).toBeVisible();
    });
    card.style.width = "";
    await waitFor(async () => {
      await expect(quote.querySelector("button")).toBeNull();
    });
  },
};

/**
 * A font that loads late with wider glyphs pushes a quote from three lines to
 * four without resizing the clamped box, so the box's observer is silent. The
 * button appears when the font set reports it has loaded.
 */
export const QuoteAfterFontSwap: Story = {
  args: {
    review: {
      ...reviewDocRound1,
      comments: (reviewDocRound1.comments ?? []).map((comment) =>
        comment.id === "2"
          ? {
              ...comment,
              quoted:
                "Which base does the control offer first, the last round or the branch point?",
            }
          : comment,
      ),
    },
  },
  play: async ({ canvasElement }) => {
    const quote = pick(canvasElement, "blockquote.quoted");
    const text = pick(quote, ".text");
    const line = Number.parseFloat(getComputedStyle(text).lineHeight);
    // Widen the glyphs until the quote is exactly three lines. The box is then
    // as tall as the clamp lets it be, and a fourth line changes nothing the
    // box's observer can see.
    let spacing = 0;
    const set = (to: number): number => {
      text.style.letterSpacing = `${to}px`;
      return text.scrollHeight;
    };
    while (set(spacing) < 3 * line - 1) {
      spacing += 0.5;
    }
    await new Promise((resolve) => setTimeout(resolve, 100));
    await expect(text.scrollHeight).toBeLessThanOrEqual(text.clientHeight);
    await expect(quote.querySelector("button")).toBeNull();
    while (set(spacing) <= text.clientHeight) {
      spacing += 0.5;
    }
    await new Promise((resolve) => setTimeout(resolve, 100));
    await expect(quote.querySelector("button")).toBeNull();
    document.fonts.dispatchEvent(new Event("loadingdone"));
    await waitFor(async () => {
      await expect(
        within(quote).getByRole("button", { name: "Show more" }),
      ).toBeVisible();
    });
  },
};

/** The quote is kept on a card of 036's answered section. */
export const QuoteInAnswered: Story = {
  args: { review: reviewAnswered },
  play: async ({ canvasElement }) => {
    const section = pick(canvasElement, ".answered");
    const quotes = [...section.querySelectorAll("blockquote.quoted")].map(
      (el) => el.querySelector(".text")?.textContent,
    );
    await expect(quotes).toEqual(["const limit = 3", "The limit is three."]);
  },
};

/** The quote is kept on a card at the file's foot, under no row. */
export const QuoteAtFoot: Story = {
  args: { review: reviewAnswered },
  play: async ({ canvasElement }) => {
    const list = pick(canvasElement, "#comments-3600a6e0b706");
    const quote = pick(list, ".comment blockquote.quoted");
    await expect(quote).toHaveTextContent("const limit = 2");
    // The row's own comment is under the row, with none.
    const thread = pick(canvasElement, "tr[data-old='3'] + tr.thread");
    await expect(quoteIn(thread)).toBeNull();
  },
};

/**
 * The comments a thread holds while they are sent: a card on its way and one
 * the server did not take, each carrying a quote, which a card under its line
 * leaves out all the same.
 */
export const QuoteThreadPending: Story = {
  args: {
    review: reviewCode,
    ui: {
      pending: [
        {
          at: { level: "line", path: worker, line: 22 },
          comment: pending(
            6,
            `${worker}:22`,
            "Is this second send needed?",
            "\treturn w.send(ctx)",
          ),
          state: "sending",
        },
        {
          at: { level: "line", path: worker, line: 22 },
          comment: pending(
            7,
            `${worker}:22`,
            "This one ignores the context.",
            "\treturn w.send(ctx)",
          ),
          state: "unsent",
        },
      ],
    },
    bar: { unsent: 1, held: true },
  },
  play: async ({ canvasElement }) => {
    const thread = pick(canvasElement, "tr[data-line='22'] + tr.thread");
    await expect(thread.querySelectorAll(".comment")).toHaveLength(2);
    await expect(within(thread).getByText("Sending…")).toBeVisible();
    await expect(thread.querySelector(".comment.unsent")).not.toBeNull();
    await expect(quoteIn(thread)).toBeNull();
  },
};

/**
 * A composer opened over a thread that has comments draws those comments in
 * its own `cards`, which leave the quote out like the thread's.
 */
export const QuoteUnderComposer: Story = {
  args: {
    review: reviewCode,
    ui: { composer: { level: "line", path: worker, line: 13 } },
  },
  play: async ({ canvasElement }) => {
    const thread = pick(canvasElement, "tr.thread");
    await expect(pick(thread, ".composer")).toBeVisible();
    await expect(thread).toHaveTextContent("worker.go:13");
    await expect(quoteIn(thread)).toBeNull();
  },
};

/** The same for a composer under a passage that has a comment. */
export const QuoteUnderPassageComposer: Story = {
  args: {
    review: reviewDoc,
    ui: {
      composer: { level: "passage", path: product, first: 7, last: 7 },
    },
  },
  play: async ({ canvasElement }) => {
    const group = pick(canvasElement, "#thread-5daa9283a671-p7-7");
    await expect(pick(group, ".composer")).toBeVisible();
    await expect(group).toHaveTextContent("Name the control here.");
    await expect(quoteIn(group)).toBeNull();
  },
};

/** A composer open on a passage that has no comment yet. */
export const ComposerOnPassage: Story = {
  args: {
    review: reviewDoc,
    ui: {
      composer: {
        level: "passage",
        path: "docs/product.md",
        first: 9,
        last: 9,
      },
    },
  },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector(".decide")).toBeNull();
    await expect(
      canvasElement.querySelector(".prose .composer .anchor"),
    ).toHaveTextContent("docs/product.md:9–9");
  },
};

/** A composer open in a file's own slot, under its comments. */
export const ComposerOnFile: Story = {
  args: {
    review: reviewCode,
    ui: {
      composer: { level: "file", path: "internal/upload/backoff.go" },
    },
  },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector(".decide")).toBeNull();
    await expect(
      canvasElement.querySelector(".filecomposer .composer"),
    ).not.toBeNull();
  },
};

/** A composer on a decided round: a comment goes out at once, and it says so. */
export const ComposerOnDecidedRound: Story = {
  args: {
    review: reviewApproved,
    ui: {
      composer: { level: "file", path: "internal/approved/limit.go" },
    },
  },
  play: async ({ canvasElement }) => {
    await expect(
      within(pick(canvasElement, ".filecomposer")).getByText(
        "Sends immediately",
      ),
    ).toBeVisible();
  },
};

/** Text in the review's own box, which is always open, steps the bar aside. */
export const ReviewBoxTyped: Story = {
  args: { review: reviewCode, ui: { reviewText: "Half a thought" } },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector(".decide")).toBeNull();
  },
};

/** The review's own box with nothing in it is not a comment being written. */
export const ReviewBoxEmpty: Story = {
  args: { review: reviewCode, ui: { reviewText: "" } },
  play: async ({ canvasElement }) => {
    await expect(pick(canvasElement, ".decide")).toBeVisible();
  },
};

/** A comment shown as the field it is edited in. */
export const EditingAComment: Story = {
  args: {
    review: reviewCode,
    ui: { editing: ["5"] },
  },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector(".decide")).toBeNull();
    await expect(
      canvasElement.querySelector(
        "tr.thread form.composer #comment-5, tr.thread form#comment-5",
      ),
    ).not.toBeNull();
  },
};

const forty = Array.from(
  { length: 40 },
  (_, i) => `Line ${i + 1} of a long note.`,
).join("\n");

/**
 * The field's cap and starting height, as the play checks read them: half of
 * the visible height, and the 64 pixels an empty field has.
 */
function field(root: HTMLElement, selector: string) {
  const area = pick(root, selector);
  const cap = Math.max(
    64,
    Math.floor((window.visualViewport?.height ?? window.innerHeight) / 2),
  );
  return { area, cap, height: area.getBoundingClientRect().height };
}

/**
 * A field with forty lines is as tall as the cap, sized by the script (an
 * inline height), and scrolls inside. A field the script never sized measures
 * a little over the starting height and has `overflow-y: auto` by default, so
 * the height is compared with the cap and not with the start.
 */
async function expectGrownToCap(root: HTMLElement, selector: string) {
  const { area, cap, height } = field(root, selector);
  await expect(area.style.height).not.toBe("");
  await expect(Math.abs(height - cap)).toBeLessThanOrEqual(1);
  await expect(area.scrollHeight).toBeGreaterThan(area.clientHeight);
  await expect(getComputedStyle(area).overflowY).toBe("auto");
}

/** A composer under a line holding forty lines grows to the cap. */
export const ComposerGrown: Story = {
  args: {
    review: reviewCode,
    ui: {
      composer: { level: "line", path: worker, line: 12 },
      composerText: forty,
    },
  },
  play: async ({ canvasElement }) => {
    await expectGrownToCap(canvasElement, "tr.thread textarea");
  },
};

/** An edit form opened on a comment of forty lines starts grown. */
export const EditGrown: Story = {
  args: {
    review: reviewCode,
    ui: { editing: ["5"], editText: { "5": forty } },
  },
  play: async ({ canvasElement }) => {
    await expectGrownToCap(canvasElement, "form#comment-5 textarea");
  },
};

/**
 * An edit form whose page holds no draft, so the field is the comment's own
 * text as its default value, on a comment of forty lines. It starts grown with
 * nothing typed.
 */
export const EditGrownFromBody: Story = {
  args: {
    review: {
      ...reviewCode,
      cards: (reviewCode.cards ?? []).map((card) =>
        card.body === null
          ? card
          : {
              ...card,
              body: {
                ...card.body,
                threads: (card.body.threads ?? []).map((thread) => ({
                  ...thread,
                  comments: (thread.comments ?? []).map((comment) =>
                    comment.id === "5" ? { ...comment, body: forty } : comment,
                  ),
                })),
              },
            },
      ),
    },
    ui: { editing: ["5"] },
  },
  play: async ({ canvasElement }) => {
    const area = pick(canvasElement, "form#comment-5 textarea");
    await expect(area).toHaveValue(forty);
    await expectGrownToCap(canvasElement, "form#comment-5 textarea");
  },
};

/** The review's own box holding forty lines grows to the cap. */
export const ReviewBoxGrown: Story = {
  args: { review: reviewCode, ui: { reviewText: forty } },
  play: async ({ canvasElement }) => {
    await expectGrownToCap(canvasElement, "form.composer textarea");
  },
};

/**
 * A composer holding two lines stays at the starting height, less the pixel
 * border a border-box field adds to its two lines of text: two lines are 64
 * pixels of text and padding, so the field is 66 and does not scroll.
 */
export const ComposerShort: Story = {
  args: {
    review: reviewCode,
    ui: {
      composer: { level: "line", path: worker, line: 12 },
      composerText: "One line.\nTwo lines.",
    },
  },
  play: async ({ canvasElement }) => {
    const { area, height } = field(canvasElement, "tr.thread textarea");
    await expect(height).toBeLessThanOrEqual(66);
    await expect(height).toBeGreaterThanOrEqual(64);
    await expect(area.scrollHeight).toBeLessThanOrEqual(area.clientHeight);
    await expect(getComputedStyle(area).overflowY).toBe("hidden");
  },
};

/**
 * A comment the server refused stays in its composer with the server's
 * sentence at the foot of the form, and what was typed is still there.
 */
export const ComposerFailed: Story = {
  args: {
    review: reviewCode,
    ui: {
      composer: { level: "line", path: "internal/upload/worker.go", line: 12 },
      composerText: "   ",
      failures: { composer: "A comment needs some text." },
    },
  },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector(".decide")).toBeNull();
    const composer = pick(canvasElement, "tr.thread .composer");
    await expect(within(composer).getByRole("alert")).toHaveTextContent(
      "A comment needs some text.",
    );
    await expect(composer.querySelector("textarea")).toHaveValue("   ");
  },
};

/** A save that reached no server says so in the edit form, which keeps its text. */
export const EditFailed: Story = {
  args: {
    review: reviewCode,
    ui: {
      editing: ["5"],
      editText: { "5": "A sharper note." },
      failures: { "edit:5": "Cannot reach Eyeball." },
    },
  },
  play: async ({ canvasElement }) => {
    await expect(canvasElement.querySelector(".decide")).toBeNull();
    const form = pick(canvasElement, "form#comment-5");
    await expect(within(form).getByRole("alert")).toHaveTextContent(
      "Cannot reach Eyeball.",
    );
    await expect(form.querySelector("textarea")).toHaveValue("A sharper note.");
  },
};

/** A delete that got no answer in time says so after the comment's actions. */
export const CommentActionsFailed: Story = {
  args: {
    review: reviewCode,
    ui: {
      failures: {
        "comment:5":
          "Eyeball did not answer in time. Nothing is known to have been sent.",
      },
    },
  },
  play: async ({ canvasElement }) => {
    const card = pick(canvasElement, "#comment-5");
    await expect(within(card).getByRole("alert")).toHaveTextContent(
      "Eyeball did not answer in time. Nothing is known to have been sent.",
    );
    await expect(
      within(card).getByRole("link", { name: "Delete" }),
    ).toBeVisible();
  },
};

/**
 * A body that did not come says so in its card, above the skeleton that still
 * holds its place, with a Retry that asks again.
 */
export const BodyFailed: Story = {
  args: {
    review: reviewDeferred,
    ui: {
      onLoad: () => undefined,
      failures: { "card:internal/deferred/big.go": "Cannot reach Eyeball." },
    },
  },
  play: async ({ canvasElement }) => {
    const card = pick(
      canvasElement,
      "details[data-path='internal/deferred/big.go']",
    );
    await expect(within(card).getByRole("alert")).toHaveTextContent(
      "Cannot reach Eyeball. Retry",
    );
    await expect(
      within(card).getByRole("button", { name: "Retry" }),
    ).toBeVisible();
    await expect(card.querySelector(".skeleton")).not.toBeNull();
  },
};

/** A Load that failed says so after the link, with the same Retry. */
export const LoadFailed: Story = {
  args: {
    review: reviewHeld,
    ui: {
      onLoad: () => undefined,
      failures: { "card:internal/held/gen.go": "Eyeball could not do that." },
    },
  },
  play: async ({ canvasElement }) => {
    const card = pick(canvasElement, ".filefacts");
    await expect(within(card).getByRole("alert")).toHaveTextContent(
      "Eyeball could not do that. Retry",
    );
    await expect(
      within(card).getByRole("link", { name: "Load anyway" }),
    ).toBeVisible();
    await expect(
      within(card).getByRole("button", { name: "Retry" }),
    ).toBeVisible();
  },
};

/** A retry that failed again says so beside the card's Retry and Delete. */
export const UnsentFailed: Story = {
  args: {
    review: reviewCode,
    ui: {
      pending: [
        {
          at: { level: "line", path: "internal/upload/worker.go", line: 22 },
          comment: pending(
            3,
            "internal/upload/worker.go:22",
            "This second send ignores the context.",
          ),
          state: "unsent",
        },
      ],
      failures: { "comment:pending-3": "Cannot reach Eyeball." },
    },
    bar: { unsent: 1, held: true },
  },
  play: async ({ canvasElement }) => {
    const card = pick(canvasElement, ".comment.unsent");
    await expect(within(card).getByRole("alert")).toHaveTextContent(
      "Cannot reach Eyeball.",
    );
    await expect(
      within(card).getByRole("button", { name: "Retry now" }),
    ).toBeVisible();
  },
};

/** The stream is down, so a verdict could not be sent. */
export const BarOffline: Story = {
  args: { review: reviewCode, bar: { offline: true, held: true } },
  play: async ({ canvasElement }) => {
    await expect(
      within(pick(canvasElement, ".decide")).getByText(
        /can.t submit a review while offline/,
      ),
    ).toBeVisible();
  },
};

/** The bar at rest: the count and the two verdicts, with no note field. */
export const BarAtRest: Story = {
  args: { review: reviewCode },
  play: async ({ canvasElement }) => {
    const bar = pick(canvasElement, ".decide");
    await expect(bar.querySelector("textarea")).toBeNull();
    await expect(within(bar).getByText("Approve")).toBeVisible();
  },
};

/** A request for changes with no comment is refused, and the bar says why. */
export const BarRefused: Story = {
  args: { review: reviewFresh, bar: { refused: true } },
  play: async ({ canvasElement }) => {
    const bar = pick(canvasElement, ".decide");
    await expect(
      within(bar).getByText("Requesting changes needs a comment."),
    ).toBeVisible();
    await expect(bar.querySelector("textarea")).toBeNull();
  },
};

/** A verdict that could not be sent says so at the foot of the bar. */
export const BarFailed: Story = {
  args: {
    review: reviewCode,
    bar: { failure: "Cannot reach Eyeball." },
  },
  play: async ({ canvasElement }) => {
    const bar = pick(canvasElement, ".decide");
    await expect(within(bar).getByRole("alert")).toHaveTextContent(
      "Cannot reach Eyeball.",
    );
    await expect(bar.querySelector("textarea")).toBeNull();
  },
};

/**
 * The screen before its view arrives, which is the one every screen below the
 * queue shows. The title, the way back and the count are part of the view, so
 * the bar has the wordmark and no eye.
 */
export const Loading: Story = {
  args: { review: reviewCode },
  render: () => <ScreenLoading />,
  play: async ({ canvasElement }) => {
    await expect(
      canvasElement.querySelector(".topbar .wordmark"),
    ).not.toBeNull();
    await expect(canvasElement.querySelector(".topbar .eye")).toBeNull();
  },
};
