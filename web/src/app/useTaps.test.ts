import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { expect, test } from "vitest";
import { DocumentBody } from "../components/DocumentBody";
import { reviewDoc } from "../fixtures";
import { tappedAt } from "./useTaps";

// The document the server drew, as the page puts it on the screen: each
// passage's markup inside the block element the app draws around it.
function drawn(): HTMLElement {
  const card = reviewDoc.cards?.find((c) => c.path === "docs/product.md");
  const passages = card?.body?.passages;
  if (passages === undefined || passages === null) {
    throw new Error("the fixture lacks the product document");
  }
  const page = document.createElement("div");
  page.innerHTML = renderToStaticMarkup(
    createElement(DocumentBody, { passages, path: "docs/product.md" }),
  );
  return page;
}

test("a removed passage of a document takes no tap, since a comment on it has no line to anchor to", () => {
  const removed = [...drawn().querySelectorAll<HTMLElement>(".blk")].filter(
    (blk) => blk.dataset["lines"] === undefined,
  );
  expect(removed.length).toBeGreaterThan(0);
  for (const blk of removed) {
    const del = blk.querySelector("del.old");
    expect(del).not.toBeNull();
    expect(tappedAt(del)).toBeUndefined();
    expect(tappedAt(blk)).toBeUndefined();
  }
});

test("a changed passage's removed text is tapped as the passage, which is commented through its new text", () => {
  const page = drawn();
  const changed = [...page.querySelectorAll<HTMLElement>(".blk.changed")].find(
    (blk) => blk.dataset["lines"] !== undefined && blk.querySelector("del.old"),
  );
  if (changed === undefined) {
    throw new Error("the fixture has no changed passage with removed text");
  }
  const first = Number(changed.dataset["lines"]?.split("-")[0]);
  expect(tappedAt(changed.querySelector("del.old"))).toEqual({
    level: "passage",
    path: "docs/product.md",
    first,
    last: first,
  });
});
