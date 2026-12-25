package render

import (
	"fmt"
	"html/template"
	"regexp"
	"strconv"
	"strings"
	"testing"

	. "github.com/onsi/gomega"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// stock is a table of three body rows, which the tests below change one way at
// a time.
const stock = "| Item | Qty |\n|---|---|\n| a | 1 |\n| b | 2 |\n| c | 3 |\n"

// The colgroup is a percentage for each column, from the longest cell in it,
// and is the same in every passage of one table. It is not in a row's key, so
// a new longest cell changes it in every row and marks only its own.
func TestDocument_tableColgroup(t *testing.T) {
	cols := regexp.MustCompile(`<colgroup>.*?</colgroup>`)
	widths := regexp.MustCompile(`width="(\d+)%"`)
	cases := []struct {
		name string
		md   string
		want string
	}{
		{
			name: "weights follow the longest cell",
			md:   "| Name | Notes |\n|---|---|\n| Bolts | M6, zinc plated |\n| Nuts | Loose |\n",
			want: `<colgroup><col width="32%"><col width="68%"></colgroup>`,
		},
		{
			name: "a short column keeps a floor",
			md:   "| a | bbbbbbbb |\n|---|---|\n| 1 | 2 |\n",
			want: `<colgroup><col width="40%"><col width="60%"></colgroup>`,
		},
		{
			name: "a long cell is capped",
			md:   "| a | b |\n|---|---|\n| " + strings.Repeat("x", 100) + " | 2 |\n",
			want: `<colgroup><col width="85%"><col width="15%"></colgroup>`,
		},
		{
			name: "three equal columns sum to 100",
			md:   "| a | b | c |\n|---|---|---|\n| 1 | 2 | 3 |\n",
			want: `<colgroup><col width="34%"><col width="33%"><col width="33%"></colgroup>`,
		},
		{
			name: "a cell's text, not its markup, is measured",
			md:   "| a | b |\n|---|---|\n| [ok](https://example.com/a/very/long/address) | 2 |\n",
			want: `<colgroup><col width="50%"><col width="50%"></colgroup>`,
		},
		{
			name: "an entity counts as one character",
			md:   "| a | b |\n|---|---|\n| &&&&&&&& | 2 |\n",
			want: `<colgroup><col width="60%"><col width="40%"></colgroup>`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			for _, part := range Document(nil, []byte(c.md), testPage()) {
				got := cols.FindString(string(part.Passage.HTML))
				g.Expect(got).To(Equal(c.want))
				sum := 0
				for _, m := range widths.FindAllStringSubmatch(got, -1) {
					n, err := strconv.Atoi(m[1])
					g.Expect(err).NotTo(HaveOccurred())
					sum += n
				}
				g.Expect(sum).To(Equal(100))
			}
		})
	}

	g := NewWithT(t)
	longer := strings.Replace(stock, "| c | 3 |", "| a cell longer than any other | 3 |", 1)
	parts := Document([]byte(stock), []byte(longer), testPage())
	first := cols.FindString(string(parts[0].Passage.HTML))
	for _, part := range parts {
		g.Expect(cols.FindString(string(part.Passage.HTML))).To(Equal(first))
	}
	g.Expect(first).NotTo(Equal(cols.FindString(string(Document(nil, []byte(stock), testPage())[0].Passage.HTML))))

	// A column added rewrites every row whole, and each keeps the new colgroup.
	wider := "| Item | Qty | Bin |\n|---|---|---|\n| a | 1 | x |\n| b | 2 | y |\n| c | 3 | z |\n"
	for _, part := range Document([]byte(stock), []byte(wider), testPage()) {
		g.Expect(strings.Count(cols.FindString(string(part.Passage.HTML)), "<col ")).To(Equal(3))
	}
}

// A fold shows a table's header with any row it shows, which a row alone
// would be without column names.
func TestDocument_tableFold(t *testing.T) {
	var rows strings.Builder
	rows.WriteString("| Item | Qty |\n|---|---|\n")
	for i := 1; i <= 10; i++ {
		fmt.Fprintf(&rows, "| r%d | %d |\n", i, i)
	}
	base := rows.String()
	p := testPage()
	p.Fold = true

	t.Run("a changed row", func(t *testing.T) {
		g := NewWithT(t)
		changed := strings.Replace(base, "| r5 | 5 |", "| r5 | 55 |", 1)
		g.Expect(outline(g, docHTML([]byte(base), []byte(changed), p))).To(Equal([]string{
			"Item Qty",
			"fold 3: r1 1 / r2 2 / r3 3",
			"r4 4",
			"marked: r5 55",
			"r6 6",
			"fold 4: r7 7 / r8 8 / r9 9 / r10 10",
		}))
	})

	t.Run("a commented row", func(t *testing.T) {
		g := NewWithT(t)
		p := p
		// r8 is on line 10.
		p.Commented = map[[2]int]struct{}{{10, 10}: {}}
		g.Expect(outline(g, docHTML([]byte(base), []byte(base), p))).To(Equal([]string{
			"Item Qty",
			"fold 7: r1 1 / r2 2 / r3 3 / r4 4 / r5 5 / r6 6 / r7 7",
			"r8 8",
			"fold 2: r9 9 / r10 10",
		}))
	})

	t.Run("a removed row", func(t *testing.T) {
		g := NewWithT(t)
		gone := strings.Replace(base, "| r5 | 5 |\n", "", 1)
		got := outline(g, docHTML([]byte(base), []byte(gone), p))
		g.Expect(got[0]).To(Equal("Item Qty"))
		g.Expect(got).To(ContainElement("removed: r5 5"))
	})
}

// Only a row's own rendering is its key, alignment included and the colgroup
// left out, so a change marks the rows it changed and no others.
func TestDocument_tableMarks(t *testing.T) {
	const (
		same = ""
		w    = markWhole
		m    = markMarked
		c    = markChanged
	)
	cases := []struct {
		name string
		old  string
		new  string
		want []string
	}{
		{
			name: "one cell",
			old:  stock,
			new:  strings.Replace(stock, "| b | 2 |", "| b | 22 |", 1),
			want: []string{same, same, m, same},
		},
		{
			name: "a row inserted marks only itself",
			old:  stock,
			new:  strings.Replace(stock, "| b | 2 |\n", "| x | 9 |\n| b | 2 |\n", 1),
			want: []string{same, same, w, same, same},
		},
		{
			name: "a row added at the end",
			old:  stock,
			new:  stock + "| d | 4 |\n",
			want: []string{same, same, same, same, w},
		},
		{
			name: "a row removed",
			old:  stock,
			new:  strings.Replace(stock, "| b | 2 |\n", "", 1),
			want: []string{same, same, markRemoved, same},
		},
		{
			name: "a header cell",
			old:  stock,
			new:  strings.Replace(stock, "Qty", "Count", 1),
			want: []string{m, same, same, same},
		},
		{
			name: "alignment marks every row and no word",
			old:  stock,
			new:  strings.Replace(stock, "|---|---|", "|---|--:|", 1),
			want: []string{c, c, c, c},
		},
		{
			name: "a new longest cell marks only its row",
			old:  stock,
			new:  strings.Replace(stock, "| c | 3 |", "| a cell longer than any other | 3 |", 1),
			want: []string{same, same, same, m},
		},
		{
			name: "a column added rewrites every row",
			old:  stock,
			new:  "| Item | Qty | Bin |\n|---|---|---|\n| a | 1 | x |\n| b | 2 | x |\n| c | 3 | x |\n",
			want: []string{w, w, w, w},
		},
		{
			name: "a column removed rewrites every row",
			old:  stock,
			new:  "| Item |\n|---|\n| a |\n| b |\n| c |\n",
			want: []string{w, w, w, w},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			out := docHTML([]byte(tc.old), []byte(tc.new), testPage())
			g.Expect(marks(g, out)).To(Equal(tc.want))
		})
	}
}

// A top-level table is its header and one passage per body row, each with its
// own line. The delimiter line has no passage, and a row of empty cells has no
// line to take a comment on. A table inside a quote stays one passage.
func TestDocument_tablePassages(t *testing.T) {
	cases := []struct {
		name string
		md   string
		want []string
	}{
		{
			name: "a header and its rows",
			md:   "Intro.\n\n| a | b |\n|---|---|\n| 1 | 2 |\n|  |  |\n| 3 | 4 |\n\n- x\n",
			want: []string{
				"paragraph 1-1",
				"header 3-3",
				"row 5-5",
				"row 0-0",
				"row 7-7",
				"item 9-9",
			},
		},
		{
			name: "a table with a header only",
			md:   "| h |\n|---|\n",
			want: []string{"header 1-1"},
		},
		{
			name: "a table in a quote stays whole",
			md:   "> | a |\n> |---|\n> | 1 |\n",
			want: []string{"quote 1-3"},
		},
		{
			name: "a table in a list item stays whole",
			md:   "- item\n\n  | a |\n  |---|\n  | 1 |\n",
			want: []string{"item 1-5"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			src := []byte(c.md)
			doc := shownMarkdown(testPage()).Parser().Parse(text.NewReader(src))
			starts := lineStarts(src)
			var got []string
			var table any
			for _, p := range passagesOf(doc, src) {
				first, last := blockRange(p.node, starts)
				kind := strings.ToLower(p.node.Kind().String())
				switch kind {
				case "tableheader":
					kind = "header"
				case "tablerow":
					kind = "row"
				case "listitem":
					kind = "item"
				case "blockquote":
					kind = "quote"
				}
				got = append(got, fmt.Sprintf("%s %d-%d", kind, first, last))
				if p.table != nil {
					if table != nil {
						g.Expect(p.table).To(BeIdenticalTo(table), "every passage knows the one table")
					}
					table = p.table
				}
			}
			g.Expect(got).To(Equal(c.want))
		})
	}
}

// A row is a table of one row: a thead for the header, a tbody for a row, and
// goldmark's stray tbody tags trimmed. A header-only table has no tbody to
// trim.
func TestDocument_tableRender(t *testing.T) {
	cases := []struct {
		name string
		md   string
		want []string
	}{
		{
			name: "a table with rows",
			md:   "| h |\n|---|\n| 1 |\n| 2 |\n",
			want: []string{"thead 1 tr", "tbody 1 tr", "tbody 1 tr"},
		},
		{
			name: "a table with a header only",
			md:   "| h |\n|---|\n",
			want: []string{"thead 1 tr"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			var got []string
			for _, part := range Document(nil, []byte(c.md), testPage()) {
				written := string(part.Passage.HTML)
				g.Expect(strings.Count(written, "<table>")).To(Equal(1))
				g.Expect(strings.Count(written, "</table>")).To(Equal(1))
				g.Expect(strings.Count(written, "<tbody>")).To(Equal(strings.Count(written, "</tbody>")))
				g.Expect(strings.Count(written, "<thead>")).To(Equal(strings.Count(written, "</thead>")))
				body := parseBody(g, template.HTML(written))
				tables := findAll(body, isElement("table"))
				g.Expect(tables).To(HaveLen(1))
				var sections []string
				for _, n := range elementChildren(tables[0]) {
					if n.Data == "colgroup" {
						continue
					}
					sections = append(sections, fmt.Sprintf("%s %d %s", n.Data, len(elementChildren(n)), elementChildren(n)[0].Data))
				}
				g.Expect(sections).To(HaveLen(1))
				got = append(got, sections[0])
			}
			g.Expect(got).To(Equal(c.want))
		})
	}
}

// A rewritten row has its old cells struck above it, and an alignment change
// marks no word.
func TestDocument_tableRewrites(t *testing.T) {
	g := NewWithT(t)
	out := docHTML([]byte(stock), []byte("| Item | Qty | Bin |\n|---|---|---|\n| a | 1 | x |\n| b | 2 | x |\n| c | 3 | x |\n"), testPage())
	var was []string
	for _, s := range shapesOf(g, out) {
		was = append(was, strings.Join(s.Was, "/"))
	}
	g.Expect(was).To(Equal([]string{"Item Qty", "a 1", "b 2", "c 3"}))

	out = docHTML([]byte(stock), []byte(strings.Replace(stock, "|---|---|", "|---|--:|", 1)), testPage())
	g.Expect(findAll(parseBody(g, out), func(n *html.Node) bool {
		return n.Type == html.ElementNode && (n.Data == "ins" || n.Data == "del")
	})).To(BeEmpty())
	g.Expect(strings.Count(string(out), `align="right"`)).To(Equal(4))
}
