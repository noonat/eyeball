import { afterEach, beforeEach, describe, expect, test } from "vitest";
import appCss from "../../../docs/design/app.css?raw";
import { nestingFinding, renderedChecks, type RenderedCheck } from "./rendered";

interface Case {
  readonly name: string;
  readonly markup: string;
  // A substring each finding set must hold, or undefined where it must be empty.
  readonly finds?: string;
}

// Written from each rule's statement, not from the check. A markup that the
// rule forbids is listed with the words its finding must hold.
const cases: Readonly<Record<string, readonly Case[]>> = {
  "rendered-classes": [
    {
      name: "an undefined class",
      markup: `<p class="agent nope">a</p>`,
      finds: "nope",
    },
    {
      name: "an undefined class on a nested svg",
      markup: `<div><svg class="nowhere"></svg></div>`,
      finds: "nowhere",
    },
    {
      name: "classes app.css and stories.css define",
      markup: `<p class="agent pill">a</p><div class="sheet-page"></div>`,
    },
    { name: "no class at all", markup: `<p>a</p>` },
  ],
  "rendered-fragments": [
    {
      name: "a link to an id nothing has",
      markup: `<a href="#nowhere">go</a>`,
      finds: "#nowhere",
    },
    {
      name: "a link whose id differs only in case",
      markup: `<h2 id="Top">t</h2><a href="#top">go</a>`,
      finds: "#top",
    },
    {
      name: "a link to an id the page has",
      markup: `<h2 id="here">h</h2><a href="#here">go</a>`,
    },
    {
      name: "a link to an escaped id the page has",
      markup: `<h2 id="a b">h</h2><a href="#a%20b">go</a>`,
    },
    { name: "a bare hash link", markup: `<a href="#">top</a>` },
    {
      name: "a link that leaves the page",
      markup: `<a href="/review/1#nowhere">go</a>`,
    },
  ],
  "rendered-icons": [
    {
      name: "an icon with no glyph class",
      markup: `<span class="i"></span>`,
      finds: "i-<name>",
    },
    {
      name: "an icon that holds text",
      markup: `<span class="i i-check">ok</span>`,
      finds: "holds text",
    },
    {
      name: "a glyph class no stylesheet defines",
      markup: `<span class="i i-nope"></span>`,
      finds: "i-nope",
    },
    {
      name: "an icon with a defined glyph",
      markup: `<span class="i i-check"></span><span class="i lg i-x"></span>`,
    },
    {
      name: "an element that only looks like an icon",
      markup: `<span class="icon-ish">text</span>`,
    },
  ],
  "rendered-agents": [
    {
      name: "a name in a paragraph beside its span",
      markup: `<span class="agent">claude-7</span><p>asked claude-7 to wait</p>`,
      finds: "claude-7",
    },
    {
      name: "a name in a second span's sibling text",
      markup: `<div><span class="agent">a-1</span> <span>a-1</span></div>`,
      finds: "a-1",
    },
    {
      name: "the name only in its span",
      markup: `<span class="agent">claude-7</span><p>asked to wait</p>`,
    },
    {
      name: "the name in prose, markdown and code",
      markup:
        `<span class="agent">claude-7</span>` +
        `<div class="prose">claude-7 said</div>` +
        `<div class="md"><p>claude-7 said</p></div>` +
        `<div class="code"><span>claude-7</span></div>`,
    },
    {
      name: "a placeholder name",
      markup: `<span class="agent">~agent</span><p>the ~agent runs</p>`,
    },
    { name: "no agent span", markup: `<p>claude-7 asked</p>` },
  ],
};

function named(name: string): RenderedCheck {
  const found = renderedChecks.find((check) => check.name === name);
  if (found === undefined) {
    throw new Error(`no check named ${name}`);
  }
  return found;
}

let style: HTMLStyleElement;
let host: HTMLElement;

// The checks project does not load preview.tsx, so the stylesheet the mask
// test reads is added here.
beforeEach(() => {
  style = document.createElement("style");
  style.textContent = appCss;
  document.head.append(style);
  host = document.createElement("div");
  document.body.append(host);
});

afterEach(() => {
  style.remove();
  host.remove();
});

test("every rendered check has a case that flags and one that passes", () => {
  for (const check of renderedChecks) {
    const own = cases[check.name] ?? [];
    expect(
      own.some((c) => c.finds !== undefined),
      check.name,
    ).toBe(true);
    expect(
      own.some((c) => c.finds === undefined),
      check.name,
    ).toBe(true);
  }
  expect(Object.keys(cases).toSorted()).toEqual(
    renderedChecks.map((check) => check.name).toSorted(),
  );
});

for (const check of renderedChecks) {
  describe(check.name, () => {
    for (const c of cases[check.name] ?? []) {
      test(c.name, () => {
        host.innerHTML = c.markup;
        const findings = check.run(host);
        if (c.finds === undefined) {
          expect(findings).toEqual([]);
        } else {
          expect(findings.length).toBeGreaterThan(0);
          expect(findings.join("\n")).toContain(c.finds);
        }
      });
    }
  });
}

test("rendered-classes reads the root's own class", () => {
  host.className = "nope";
  const findings = named("rendered-classes").run(host);
  expect(findings.join("\n")).toContain("nope");
});

test("rendered-icons flags an icon outside the document, whose mask is unknown", () => {
  const detached = document.createElement("div");
  detached.innerHTML = `<span class="i i-check"></span>`;
  const findings = named("rendered-icons").run(detached);
  expect(findings.join("\n")).toContain("i-check");
});

describe("nestingFinding", () => {
  test("flags React's report of a div inside a p", () => {
    const finding = nestingFinding([
      "In HTML, %s cannot be a child of <%s>.%s\nThis will cause a hydration error.%s",
      "<div>",
      "p",
      "",
      "\n  <p>\n    <div>",
    ]);
    expect(finding).toBe("In HTML, <div> cannot be a child of <p>.");
  });

  test("flags the descendant wording", () => {
    const finding = nestingFinding([
      "In HTML, %s cannot be a descendant of <%s>.\nThis will cause a hydration error.%s",
      "<a>",
      "a",
      "",
    ]);
    expect(finding).toBe("In HTML, <a> cannot be a descendant of <a>.");
  });

  test("passes any other console.error", () => {
    expect(nestingFinding(["Warning: a key is missing"])).toBeUndefined();
    expect(nestingFinding([new Error("In HTML, boom")])).toBeUndefined();
    expect(nestingFinding([])).toBeUndefined();
    expect(nestingFinding(["The text In HTML, appears later"])).toBeUndefined();
  });
});
