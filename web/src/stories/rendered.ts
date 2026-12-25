// The markup rules, run over the DOM a story draws. A story's own test calls
// them from the preview's afterEach, so a screen is held to them without
// anyone listing it, and a class built at render time, such as the tone of a
// pill or the i-${name} of an icon, is read as the browser has it.
import appCss from "../../../docs/design/app.css?raw";
import storiesCss from "./stories.css?raw";

/** One rule: a name for the finding, and what it reports for a canvas. */
export interface RenderedCheck {
  readonly name: string;
  readonly run: (root: Element) => readonly string[];
}

/** Every element of the canvas, the root included. */
function elementsOf(root: Element): Element[] {
  return [root, ...root.querySelectorAll("*")];
}

/** The class names a selector writes, with quoted strings left out. */
function classesOfSelector(selector: string): string[] {
  const bare = selector.replace(/"[^"]*"|'[^']*'/g, "");
  return [...bare.matchAll(/\.(-?[_a-zA-Z][\w-]*)/g)].flatMap((m) =>
    m[1] === undefined ? [] : [m[1]],
  );
}

/** Adds the classes of a rule and of every rule nested in it. */
function collect(rules: CSSRuleList, into: Set<string>): void {
  for (const rule of rules) {
    if (rule instanceof CSSStyleRule) {
      for (const name of classesOfSelector(rule.selectorText)) {
        into.add(name);
      }
    }
    // @media, @supports, @layer and a nested style rule all hold more rules.
    if ("cssRules" in rule && rule.cssRules instanceof CSSRuleList) {
      collect(rule.cssRules, into);
    }
  }
}

let defined: ReadonlySet<string> | undefined;

/**
 * The classes app.css and stories.css define. They are read from the source
 * text and a constructable sheet, so the set does not depend on which sheets
 * the page happened to load.
 */
function definedClasses(): ReadonlySet<string> {
  if (defined === undefined) {
    const names = new Set<string>();
    for (const text of [appCss, storiesCss]) {
      const sheet = new CSSStyleSheet();
      sheet.replaceSync(text);
      collect(sheet.cssRules, names);
    }
    defined = names;
  }
  return defined;
}

const renderedClasses: RenderedCheck = {
  name: "rendered-classes",
  run(root) {
    const known = definedClasses();
    const findings = new Set<string>();
    for (const el of elementsOf(root)) {
      for (const name of el.classList) {
        if (!known.has(name)) {
          findings.add(`class ${name} is defined by no stylesheet`);
        }
      }
    }
    return [...findings];
  },
};

const renderedFragments: RenderedCheck = {
  name: "rendered-fragments",
  run(root) {
    const findings: string[] = [];
    for (const link of root.querySelectorAll('a[href^="#"]')) {
      const href = link.getAttribute("href") ?? "#";
      if (href.length <= 1) {
        continue;
      }
      const raw = href.slice(1);
      let id = raw;
      try {
        id = decodeURIComponent(raw);
      } catch {
        // A malformed escape is looked up as written.
      }
      if (link.ownerDocument.getElementById(id) === null) {
        findings.push(`link ${href} points at an id the document lacks`);
      }
    }
    return findings;
  },
};

const renderedIcons: RenderedCheck = {
  name: "rendered-icons",
  run(root) {
    const findings: string[] = [];
    for (const icon of elementsOf(root).filter((el) => el.matches(".i"))) {
      const glyph = [...icon.classList].find((name) => name.startsWith("i-"));
      if (glyph === undefined) {
        findings.push("an icon has no i-<name> class");
        continue;
      }
      if ((icon.textContent ?? "").trim() !== "") {
        findings.push(`icon ${glyph} holds text`);
      }
      // An undefined i-<name> leaves --icon unset, and the declaration that
      // reads it is invalid at computed-value time, so the mask is none.
      const mask = getComputedStyle(icon).maskImage;
      if (mask === "none" || mask === "") {
        findings.push(`icon ${glyph} draws no glyph, its mask is ${mask}`);
      }
    }
    return findings;
  },
};

/** Elements whose text is what a file or a comment says, not the surface's. */
const quoted = ".agent, .prose, .md, .code";

/** The names an .agent span displays, placeholders starting with ~ left out. */
function agentNames(root: Element): string[] {
  const names = new Set<string>();
  for (const span of elementsOf(root).filter((el) => el.matches(".agent"))) {
    const name = (span.textContent ?? "").trim();
    if (name !== "" && !name.startsWith("~")) {
      names.add(name);
    }
  }
  return [...names];
}

/** The canvas's text outside every quoted element. */
function surfaceText(root: Element): string {
  const walker = root.ownerDocument.createTreeWalker(
    root,
    NodeFilter.SHOW_TEXT,
  );
  const parts: string[] = [];
  for (let node = walker.nextNode(); node !== null; node = walker.nextNode()) {
    if (node.parentElement?.closest(quoted) === null) {
      parts.push(node.textContent ?? "");
    }
  }
  return parts.join(" ");
}

const renderedAgents: RenderedCheck = {
  name: "rendered-agents",
  run(root) {
    const names = agentNames(root);
    if (names.length === 0) {
      return [];
    }
    const text = surfaceText(root);
    return names
      .filter((name) => text.includes(name))
      .map(
        (name) =>
          `prose names the agent ${name}, which an .agent span displays`,
      );
  },
};

/** The checks that read a canvas. The nesting rule reads the console instead. */
export const renderedChecks: readonly RenderedCheck[] = [
  renderedClasses,
  renderedFragments,
  renderedIcons,
  renderedAgents,
];

/**
 * A finding for a console.error call React makes about markup a browser would
 * repair, or nothing for any other call. React passes a format string that
 * begins "In HTML," and fills each %s from the arguments after it.
 */
export function nestingFinding(args: readonly unknown[]): string | undefined {
  const [format, ...rest] = args;
  if (typeof format !== "string" || !format.startsWith("In HTML,")) {
    return undefined;
  }
  let next = 0;
  const filled = format.replace(/%s/g, () => {
    const value = rest[next++];
    return typeof value === "string" ? value : "";
  });
  return filled.split("\n")[0];
}
