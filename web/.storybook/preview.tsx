import type { Preview } from "@storybook/react-vite";
import { MemoryRouter } from "react-router";
import "../../docs/design/app.css";
import "../src/stories/stories.css";
import { Framed, type Frame } from "../src/stories/Framed";
import { nestingFinding, renderedChecks } from "../src/stories/rendered";
import { ThemeStamp, type Theme } from "../src/stories/ThemeStamp";

function isTheme(value: unknown): value is Theme {
  return value === "light" || value === "dark";
}

// What React reported about nesting while the story drew, which is the one rule
// the console holds and the DOM does not.
let nesting: string[] = [];

const preview: Preview = {
  // The spy wraps console.error and still calls it, so a report stays visible
  // in the test log. The cleanup restores it before the next story.
  beforeEach() {
    nesting = [];
    const original = console.error;
    console.error = (...args: unknown[]) => {
      const finding = nestingFinding(args);
      if (finding !== undefined) {
        nesting.push(finding);
      }
      original(...args);
    };
    return () => {
      console.error = original;
    };
  },
  // The canvas element itself is passed, not its first child. It is the
  // story's own container and carries no class of its own, so a class on it
  // is a finding as well, and the root is the one place a decorator's wrapper
  // cannot hide a fault.
  afterEach({ canvasElement, title, name }) {
    const findings = [
      ...nesting.map((finding) => `rendered-nesting: ${finding}`),
      ...renderedChecks.flatMap((check) =>
        check.run(canvasElement).map((finding) => `${check.name}: ${finding}`),
      ),
    ];
    if (findings.length > 0) {
      throw new Error(
        `${title} / ${name} breaks the markup rules:\n${findings.join("\n")}`,
      );
    }
  },
  initialGlobals: { theme: "light" },
  globalTypes: {
    theme: {
      description: "The surface's theme, stamped as data-theme on <html>",
      toolbar: {
        title: "Theme",
        icon: "circlehollow",
        items: ["light", "dark"],
        dynamicTitle: true,
      },
    },
  },
  parameters: {
    layout: "fullscreen",
    // Every story is also a test, and an accessibility violation fails it.
    a11y: { test: "error" },
  },
  decorators: [
    (Story, context) => {
      // A story that pins a theme wins over the toolbar.
      const pinned: unknown = context.parameters["theme"];
      const chosen: unknown = context.globals["theme"];
      const theme = [pinned, chosen].find(isTheme) ?? "light";
      const frame: Frame =
        context.parameters["frame"] === "screen" ? "screen" : "page";
      // A link draws a router link for an address the app draws, which needs a
      // router. Nothing here moves it, so a memory router is enough.
      return (
        <MemoryRouter>
          <ThemeStamp theme={theme}>
            <Framed frame={frame}>
              <Story />
            </Framed>
          </ThemeStamp>
        </MemoryRouter>
      );
    },
  ],
};

export default preview;
