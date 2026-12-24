package render

import (
	"strings"
	"testing"

	. "github.com/onsi/gomega"
)

func TestComment_asADocument(t *testing.T) {
	g := NewWithT(t)
	body := "Two points:\n\n- a `code span`\n\nsee [the plan](../plan.md) and [root](/docs/product.md)\n\nhttps://example.com/x\n"
	page := testPage()
	page.Path = "docs/sub/note.md"
	got := Comment(body, page)
	var want strings.Builder
	for _, part := range Document(nil, []byte(body), page) {
		want.WriteString(string(part.Passage.Body))
	}

	// A document's passages are written one to an element, with no newline
	// between them.
	g.Expect(strings.ReplaceAll(got, "\n", "")).To(Equal(strings.ReplaceAll(want.String(), "\n", "")), "a comment renders as the document's passages do")
	g.Expect(got).To(ContainSubstring("<li>a <code>code span</code></li>"))
	g.Expect(got).To(ContainSubstring(`<a href="/f/docs/plan.md">the plan</a>`), "a relative link resolves against the file's directory")
	g.Expect(got).To(ContainSubstring(`<a href="/f/docs/product.md">root</a>`))
	g.Expect(got).To(ContainSubstring(`<a href="https://example.com/x">`))
}

func TestComment_atTheRoot(t *testing.T) {
	g := NewWithT(t)
	page := testPage()
	page.Path = ""
	g.Expect(Comment("[a](docs/a.md)", page)).To(ContainSubstring(`<a href="/f/docs/a.md">a</a>`))
}

func TestComment_fencedCodeIsHighlighted(t *testing.T) {
	g := NewWithT(t)
	got := Comment("```go\nfunc f() {}\n```\n", testPage())
	g.Expect(got).To(ContainSubstring("<pre><code>"))
	g.Expect(got).To(ContainSubstring(`<span class="`))
}

func TestComment_htmlBlockPlaceholder(t *testing.T) {
	g := NewWithT(t)
	got := Comment("<div>hi</div>\n", testPage())
	g.Expect(got).To(Equal("<p class=\"hint\">This block is HTML, which is not rendered.</p>\n"), "no Source link, a comment has no Source view")
}

func TestComment_unsafeIsRefused(t *testing.T) {
	g := NewWithT(t)
	got := Comment("<script>alert(1)</script>\n\n[x](javascript:alert(1)) and <img src=x onerror=alert(2)> and [y](vscode://file/x)\n", testPage())
	g.Expect(strings.ToLower(got)).NotTo(ContainSubstring("<script"))
	g.Expect(strings.ToLower(got)).NotTo(ContainSubstring("javascript:"))
	g.Expect(strings.ToLower(got)).NotTo(ContainSubstring("onerror"))
	g.Expect(got).NotTo(ContainSubstring("vscode:"))
	g.Expect(got).To(ContainSubstring("x and "), "a refused link keeps its text")
}
