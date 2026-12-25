import type { Meta, StoryObj } from "@storybook/react-vite";
import { useEffect, useState, type ReactNode } from "react";
import { expect, userEvent } from "storybook/test";
import type { Comment } from "../api/types";
import { CommentCard } from "../components/CommentCard";
import { CommentGroup, ThreadRow } from "../components/CommentList";
import { CommentEdit } from "../components/CommentEdit";
import { Composer } from "../components/Composer";
import { composerId, type ComposerAt } from "../components/composerAt";
import { Tally } from "../components/DecisionBar";
import { reviewApproved, reviewCode, reviewDoc } from "../fixtures";
import { must, pick } from "./must";

const meta = {
  title: "Review/Parts",
  parameters: { frame: "page" },
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

/** A fragment that is a row of a code table, which needs a table around it. */
function Row({ children }: { readonly children: ReactNode }) {
  return (
    <table>
      <tbody>{children}</tbody>
    </table>
  );
}

// The comments the fragments hold, as the round views send them.
const workerCard = reviewCode.cards?.[1];
const lineComment = must(
  workerCard?.body?.threads?.[0]?.comments?.[0],
  "comment on the worker's line",
);
const lateComment = must(reviewApproved.acting?.comments?.[0], "late comment");
const releasedComment = must(
  reviewApproved.cards?.[0]?.body?.comments?.[0],
  "released comment",
);
const passageThread = reviewDoc.cards?.[0]?.body?.passages
  ?.map((part) => part.passage?.thread)
  .find((thread) => thread !== null && thread !== undefined);
const passageComment = must(passageThread?.comments?.[0], "passage comment");

const backoff = must(reviewCode.cards?.[0]?.id, "backoff card");
const worker = must(workerCard?.id, "worker card");
const product = must(reviewDoc.cards?.[0]?.id, "product card");
const limit = must(reviewApproved.cards?.[0]?.id, "limit card");

/** A comment built as the server's answer for a write, which no view holds. */
function comment(
  id: number,
  where: string,
  body: string,
  quoted = "",
  late = false,
): Comment {
  return {
    id: String(id),
    href: `/reviews/8/comments/${id}`,
    where,
    quoted,
    body,
    html: `<p>${body}</p>\n`,
    late,
    editable: !late,
  };
}

const at = {
  review: { level: "review" },
  backoff: { level: "file", path: "internal/upload/backoff.go" },
  line: { level: "line", path: "internal/upload/worker.go", line: 13 },
  empty: { level: "line", path: "internal/upload/worker.go", line: 12 },
  removed: {
    level: "file",
    path: "internal/upload/worker.go",
    oldLine: 13,
  },
  passage: { level: "passage", path: "docs/product.md", first: 9, last: 9 },
  commented: { level: "passage", path: "docs/product.md", first: 7, last: 7 },
  product: { level: "file", path: "docs/product.md" },
  limit: { level: "file", path: "internal/approved/limit.go" },
} as const satisfies Record<string, ComposerAt>;

/** The review's own composer. */
export const ComposerReview: Story = {
  render: () => <Composer at={at.review} id="comments-review" late={false} />,
};

/** A file's composer, in the file's slot. */
export const ComposerFile: Story = {
  render: () => (
    <Composer
      at={at.backoff}
      id={composerId(at.backoff, backoff)}
      late={false}
    />
  ),
};

/** A line's composer, under the line, with the comment already on it above. */
export const ComposerLine: Story = {
  render: () => (
    <Row>
      <Composer
        at={at.line}
        id={composerId(at.line, worker)}
        late={false}
        cards={<CommentCard comment={lineComment} />}
      />
    </Row>
  ),
};

/** A line with no comment yet. */
export const ComposerLineEmpty: Story = {
  render: () => (
    <Row>
      <Composer at={at.empty} id={composerId(at.empty, worker)} late={false} />
    </Row>
  ),
};

/** A removed row's composer, which is the file's comment quoting the row. */
export const ComposerRemoved: Story = {
  render: () => (
    <Row>
      <Composer
        at={at.removed}
        id={composerId(at.removed, worker)}
        late={false}
      />
    </Row>
  ),
};

/** A passage's composer, in a group under the passage. */
export const ComposerPassage: Story = {
  render: () => (
    <Composer
      at={at.passage}
      id={composerId(at.passage, product)}
      late={false}
    />
  ),
};

/** A passage that has a comment, with the composer below it. */
export const ComposerPassageCommented: Story = {
  render: () => (
    <Composer
      at={at.commented}
      id={passageThread?.id ?? ""}
      late={false}
      cards={<CommentCard comment={passageComment} />}
    />
  ),
};

/**
 * A removed row's composer on the whole-review comparison. The comparison is in
 * a hidden field, which the request test holds.
 */
export const ComposerRemovedWhole: Story = {
  render: () => (
    <Row>
      <Composer
        at={at.removed}
        id={composerId(at.removed, worker)}
        late={false}
      />
    </Row>
  ),
};

/** On a decided round the hint says a comment is sent at once. */
export const ComposerLate: Story = {
  render: () => (
    <Composer at={at.limit} id={composerId(at.limit, limit)} late />
  ),
};

/** The review's own composer on a decided round. */
export const ComposerLateReview: Story = {
  render: () => <Composer at={at.review} id="comments-review" late />,
};

/** A comment of an open round, with Edit and Delete. */
export const CommentOpen: Story = {
  render: () => <CommentCard comment={lineComment} />,
};

/** The same comment as the field it is edited in. */
export const CommentEditing: Story = {
  render: () => <CommentEdit comment={lineComment} />,
};

/** A comment written after the verdict, which cannot change. */
export const CommentAfterVerdict: Story = {
  render: () => <CommentCard comment={lateComment} />,
};

/** A comment that went out with the verdict, which cannot change. */
export const CommentReleased: Story = {
  render: () => <CommentCard comment={releasedComment} />,
};

/** The count after a comment is deleted. */
export const TallyAfterDelete: Story = {
  render: () => <Tally count={5} />,
};

/** The answer to a comment on a line: its thread, then the count. */
export const AnswerLine: Story = {
  render: () => (
    <Row>
      <ThreadRow
        id="thread-4356bb35505e-6"
        comments={[
          comment(
            16,
            "internal/forms/a.go:6",
            "Why not return the error?",
            'return errors.New("later")',
          ),
        ]}
      />
    </Row>
  ),
};

/** The second comment on the same line joins the first. */
export const AnswerLineSecond: Story = {
  render: () => (
    <Row>
      <ThreadRow
        id="thread-4356bb35505e-6"
        comments={[
          comment(
            16,
            "internal/forms/a.go:6",
            "Why not return the error?",
            'return errors.New("later")',
          ),
          comment(
            17,
            "internal/forms/a.go:6",
            "A second thought on the same line.",
            'return errors.New("later")',
          ),
        ]}
      />
    </Row>
  ),
};

/** The answer to a comment on a passage. */
export const AnswerPassage: Story = {
  render: () => (
    <CommentGroup
      id="thread-d38ea5e7ffac-p7-7"
      comments={[
        comment(
          18,
          "internal/forms/doc/forms.md:7",
          "This sentence needs a number.",
          "A key that was stored stores nothing new.",
        ),
      ]}
    />
  ),
};

/** The answer to a comment on a file: the file's list. */
export const AnswerFile: Story = {
  render: () => (
    <CommentGroup
      id="comments-4356bb35505e"
      comments={[comment(15, "internal/forms/a.go", "This file wants a test.")]}
    />
  ),
};

/** The answer to a comment on the review: its list. */
export const AnswerReview: Story = {
  render: () => (
    <CommentGroup
      id="comments-review"
      comments={[
        comment(14, "This review", "Say what the failure looks like."),
      ]}
    />
  ),
};

/** On a decided round the new comment is marked as sent after the verdict. */
export const AnswerLate: Story = {
  render: () => (
    <CommentGroup
      id="comments-1789eb48ac9e"
      comments={[
        {
          ...releasedComment,
          href: `/reviews/3/comments/8`,
          editable: false,
        },
        {
          ...comment(
            20,
            "internal/approved/limit.go",
            "Sent at once.",
            "",
            true,
          ),
          href: "/reviews/3/comments/20",
        },
      ]}
    />
  ),
};

/**
 * Typing in a field that is at the cap changes no scroll position. The field is
 * measured at `height: auto`, which shortens a page that ends just below it, so
 * the position must be put back in the same task or each key scrolls the page
 * up by what the measure took away. The clamp queues a scroll event even when
 * the position is put back, so the check is of `scrollY` itself.
 */
export const FieldTypingDoesNotScroll: Story = {
  render: () => (
    <>
      <div style={{ height: 1200 }} />
      <Composer at={at.review} id="comments-review" late={false} />
    </>
  ),
  play: async ({ canvasElement }) => {
    // Chromium's scroll anchoring puts the position back after the measure on
    // its own, and WebKit has none, so it is turned off to test the code that
    // does the same for the phone.
    document.documentElement.style.overflowAnchor = "none";
    const area = pick(canvasElement, "textarea");
    await userEvent.click(area);
    await userEvent.type(area, "Line of text.\n".repeat(30), { delay: 0 });
    const cap = Math.floor((window.visualViewport?.height ?? innerHeight) / 2);
    await expect(area.getBoundingClientRect().height).toBeLessThanOrEqual(cap);
    window.scrollTo(0, document.documentElement.scrollHeight);
    const rest = window.scrollY;
    await userEvent.type(area, "More text.\n".repeat(5), { delay: 0 });
    await new Promise((resolve) => setTimeout(resolve, 100));
    await expect(window.scrollY).toBe(rest);
    document.documentElement.style.overflowAnchor = "";
  },
};

/**
 * Typing in a form that has room above the keyboard's edge moves the page by
 * nothing, however far the field grows. A growth that scrolled the page on
 * each line would fail here at the first key.
 */
export const FieldGrowthMidPageDoesNotScroll: Story = {
  render: () => (
    <>
      <div style={{ height: 600 }} />
      <Composer at={at.review} id="comments-review" late={false} />
      <div style={{ height: 3000 }} />
    </>
  ),
  play: async ({ canvasElement }) => {
    const area = pick(canvasElement, "textarea");
    window.scrollTo(0, area.getBoundingClientRect().top + scrollY - 100);
    const rest = window.scrollY;
    await userEvent.click(area);
    await expect(window.scrollY).toBe(rest);
    await userEvent.type(area, "Line of text.\n".repeat(30), { delay: 0 });
    // Thirty lines are 720 pixels of text, so a field that grew at all is
    // well past the 66 an empty one measures.
    await expect(area.getBoundingClientRect().height).toBeGreaterThan(150);
    await expect(window.scrollY).toBe(rest);
  },
};

const long = Array.from({ length: 40 }, (_, i) => `Line ${i + 1}.`).join("\n");

/** A review box whose text the page holds, and a button that fills it. */
function Filled({ children }: { readonly children?: ReactNode }) {
  const [text, setText] = useState("");
  return (
    <>
      <button
        type="button"
        onClick={() => {
          setText(long);
        }}
      >
        Fill
      </button>
      <div style={{ height: 2000 }} />
      <Composer
        at={at.review}
        id="comments-review"
        late={false}
        text={text}
        onText={setText}
      />
      {children}
    </>
  );
}

/**
 * A field that grows with no focus, as a draft restored below the screen does,
 * leaves the page where it was. Without the focus guard the fit would scroll to
 * keep the form's foot above the keyboard's edge, which here is the screen's.
 */
export const FieldWithoutFocusDoesNotScroll: Story = {
  render: () => <Filled />,
  play: async ({ canvasElement }) => {
    window.scrollTo(0, 0);
    await userEvent.click(pick(canvasElement, "button"));
    const area = pick(canvasElement, "textarea");
    await expect(area.getBoundingClientRect().height).toBeGreaterThan(150);
    await expect(window.scrollY).toBe(0);
  },
};

/**
 * A key that leaves a capped field at its height does not fit the form again.
 * The form's foot is under the screen's edge here, so a fit on every key would
 * scroll the page.
 */
export const KeyAtTheCapDoesNotScroll: Story = {
  render: () => <Filled />,
  play: async ({ canvasElement }) => {
    window.scrollTo(0, 0);
    await userEvent.click(pick(canvasElement, "button"));
    const area = pick(canvasElement, "textarea");
    window.scrollTo(0, area.getBoundingClientRect().top + scrollY - 700);
    const rest = window.scrollY;
    await expect(area.getBoundingClientRect().bottom).toBeLessThan(
      innerHeight + 400,
    );
    area.focus({ preventScroll: true });
    await userEvent.keyboard("x");
    await expect(window.scrollY).toBe(rest);
  },
};

/** A hidden parent that a button shows, with a button that only renders again. */
function Hidden() {
  const [, setTick] = useState(0);
  return (
    <>
      <button
        type="button"
        onClick={() => {
          setTick((tick) => tick + 1);
        }}
      >
        Render
      </button>
      <div id="hidden" style={{ display: "none" }}>
        <Composer
          at={at.review}
          id="comments-review"
          late={false}
          text={long}
          onText={() => undefined}
        />
      </div>
    </>
  );
}

/**
 * A field mounted where it is not drawn is left unsized, and is sized by the
 * next render or by its focus once it is drawn. One measured while hidden would
 * read a height of zero, be set to the starting height with its text cut, and
 * be recorded as sized.
 */
export const FieldHiddenThenShown: Story = {
  render: () => <Hidden />,
  play: async ({ canvasElement }) => {
    const area = pick(canvasElement, "textarea");
    await expect(area.style.height).toBe("");
    pick(canvasElement, "#hidden").style.display = "";
    await userEvent.click(pick(canvasElement, "button"));
    await expect(area.getBoundingClientRect().height).toBeGreaterThan(150);
    // And by its focus, when nothing else renders it.
    area.style.height = "";
    area.focus({ preventScroll: true });
    await expect(area.getBoundingClientRect().height).toBeGreaterThan(150);
  },
};

/** A stand-in for the visual viewport, shorter than the window as with a keyboard. */
class FakeViewport extends EventTarget {
  readonly height = 300;
  readonly offsetTop = 0;
}

/** The cap follows `visualViewport.height`, not the layout viewport. */
export const FieldCapFollowsVisualViewport: Story = {
  render: () => <Faked />,
  play: async ({ canvasElement }) => {
    const area = pick(canvasElement, "textarea");
    await expect(innerHeight).toBeGreaterThan(700);
    await expect(
      Math.abs(area.getBoundingClientRect().height - 150),
    ).toBeLessThanOrEqual(1);
  },
};

const fake = new FakeViewport();

/** A composer holding forty lines, laid out under a fake visual viewport. */
function Faked() {
  // The stand-in is in place before the field's layout effect reads the cap,
  // and goes with the story.
  Object.defineProperty(window, "visualViewport", {
    value: fake,
    configurable: true,
  });
  useEffect(
    () => () => {
      Reflect.deleteProperty(window, "visualViewport");
    },
    [],
  );
  return (
    <Composer
      at={at.review}
      id="comments-review"
      late={false}
      text={long}
      onText={() => undefined}
    />
  );
}
