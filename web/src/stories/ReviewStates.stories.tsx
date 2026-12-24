import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, within } from "storybook/test";
import type { Comment } from "../api/types";
import { pick } from "./must";
import { stored, withFileComments, withRemovedThread } from "./removedThread";
import { ReviewScreen } from "../components/ReviewScreen";
import { ScreenLoading } from "../components/ScreenLoading";
import {
  reviewApproved,
  reviewCode,
  reviewDeferred,
  reviewDoc,
  reviewEarlier,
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
const removedAt = { level: "file", path: worker, oldLine: 3 } as const;
const removedRow = (canvas: HTMLElement) => pick(canvas, "tr[data-old='3']");

/** A comment stored from a removed row, in a thread under that row. */
export const RemovedLineComment: Story = {
  args: {
    review: withRemovedThread(reviewCode, worker, 3, [
      stored(
        201,
        `${worker}, removed line 3 of round 1`,
        "Why was this send dropped?",
      ),
    ]),
  },
  play: async ({ canvasElement }) => {
    const thread = removedRow(canvasElement).nextElementSibling;
    await expect(thread).toHaveClass("thread");
    await expect(thread).toHaveAttribute("id", "thread-6feac3716839-o3");
    await expect(thread).toHaveTextContent("Why was this send dropped?");
  },
};

/** A composer open under a removed row, above the comment already there. */
export const ComposerOnRemovedLineCommented: Story = {
  args: {
    review: withRemovedThread(reviewCode, worker, 3, [
      stored(
        201,
        `${worker}, removed line 3 of round 1`,
        "Why was this send dropped?",
      ),
    ]),
    ui: { composer: removedAt },
  },
  play: async ({ canvasElement }) => {
    const thread = pick(canvasElement, "tr[data-old='3'] + tr.thread");
    const body = pick(thread, ".thread-body");
    await expect(body.firstElementChild).toHaveClass("comment");
    await expect(pick(thread, ".composer")).toBeVisible();
    await expect(
      body.firstElementChild?.compareDocumentPosition(pick(thread, "textarea")),
    ).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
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
 * A decided round's thread under a removed row. The comment's actions follow
 * its own `editable` flag, which the server clears once a round is decided.
 */
export const RemovedLineDecided: Story = {
  args: {
    review: withRemovedThread(reviewApproved, "internal/approved/limit.go", 3, [
      stored(
        202,
        "internal/approved/limit.go, removed line 3 of round 1",
        "This limit was needed.",
        false,
      ),
    ]),
  },
  play: async ({ canvasElement }) => {
    await expect(pick(canvasElement, ".brief .pill.approved")).toBeVisible();
    const card = pick(canvasElement, "tr[data-old='3'] + tr.thread .comment");
    await expect(card).toHaveTextContent("This limit was needed.");
    await expect(card.querySelector(".acts")).toBeNull();
  },
};

/**
 * A round that takes no comments, which has a thread patched in under a
 * removed row. Nothing is drawn under the row, as under a line.
 */
export const RemovedLineNotActing: Story = {
  args: {
    review: withRemovedThread(reviewEarlier, "internal/outbox/drain.go", 3, [
      stored(205, "internal/outbox/drain.go, removed line 3", "Not drawn."),
    ]),
  },
  play: async ({ canvasElement }) => {
    await expect(pick(canvasElement, "tr[data-old='3']")).toBeVisible();
    await expect(canvasElement.querySelector("tr.thread")).toBeNull();
    await expect(canvasElement).not.toHaveTextContent("Not drawn.");
  },
};

/**
 * Comments at a file's foot, a visual check of the two labels: one with its
 * removed line, and one stored before the old line was kept, which says only
 * the file. It draws the cards as given and guards no placement code.
 */
export const RemovedLineAtFoot: Story = {
  args: {
    review: withFileComments(reviewCode, worker, [
      stored(
        203,
        `${worker}, removed line 3 of the base`,
        "Read against the base, this row has no thread.",
      ),
      stored(204, worker, "A comment stored before the old line was kept."),
    ]),
  },
  play: async ({ canvasElement }) => {
    const list = pick(canvasElement, "#comments-6feac3716839");
    const wheres = [...list.querySelectorAll(".comment .where")].map(
      (el) => el.textContent,
    );
    await expect(wheres).toContain(`${worker}, removed line 3 of the base`);
    await expect(wheres).toContain(worker);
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
