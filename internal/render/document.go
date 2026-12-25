package render

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"html/template"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/noonat/eyeball/internal/diff"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/renderer"
	ghtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

const (
	// keptHTML opens a block that did not change, with its range.
	keptHTML = `<div class="` + classBlk + `"%s>`
	// changedHTML opens a changed block, with its range. A changed block
	// with no range is a removed run, which is not in the round's file and
	// takes no comment.
	changedHTML = `<div class="` + classBlk + ` ` + classChanged + `"%s>`
	// oldHTML opens the text of one passage a change replaced, struck through
	// above what replaced it, or alone where nothing did.
	oldHTML = `<del class="` + classOld + `">`
	// wholeHTML opens a new passage that replaced no one passage, tinted as a
	// whole rather than marked word by word.
	wholeHTML = `<ins class="` + classWhole + `">`
)

// Passage is one passage of a rendered document, as markup the renderer wrote.
type Passage struct {
	// HTML is the passage's markup, ending in a newline: its block element and
	// what is inside it.
	HTML template.HTML
	// Body is what is inside the passage's block element, which a page that
	// draws the element itself inserts.
	Body template.HTML
	// First and Last are the source lines the passage covers, and zero for a
	// run a change removed, which is not in the new file and takes no comment.
	First, Last int
	// Changed says the passage was added, or differs from the old side.
	Changed bool
	// Table is the table the passage is the header or a row of, and nil
	// outside a table. A removed run between two passages of one table
	// belongs to it, and one at the table's edge belongs to none.
	Table *Table
}

// Table says which table a passage belongs to and how wide the table asks to
// be, so a page can draw one box around its rows.
type Table struct {
	// Key is the same for the header and every row of one table and differs
	// between two tables of one document. It is an ordinal from 1, and means
	// nothing across documents.
	Key int
	// Chars is the sum of the table's column weights, in characters, cell
	// padding included: the same weights its colgroup's percentages are made
	// from. Each weight is the column's longest cell, capped at maxWeight, plus
	// cellPadding, which was sized on one "0" measuring 8.106 pixels at --t-sm
	// with Literata loaded.
	Chars int
}

// Part is one entry of a rendered document: a passage, or a fold holding a run
// of unchanged passages. A fold is the entry whose Fold is not empty, and a
// run is two or more, so a fold never holds one.
type Part struct {
	// Passage is the passage, and is empty for a fold.
	Passage Passage
	// Fold is the run of passages folded into one line that opens in place.
	Fold []Passage
}

// Document renders a markdown document with what changed against old marked
// passage by passage, as a list. An old side with no passages marks nothing: an
// empty base and a new file read the same way, and marking every passage marks
// none.
//
// With p.Fold set, only what changed is shown: each changed passage, the
// nearest heading at or above it, one passage on each side, and any passage
// whose range is in p.Commented. Every other run of two or more passages folds
// into one entry that opens in place. A run of one is shown, since its fold
// line would take as much room as the passage. Nothing folds where nothing was
// compared, against an empty base or past the comparison's limit.
func Document(old, new []byte, p Page) []Part {
	oldSide, newSide := keyed(old), keyed(new)
	shown := shownMarkdown(p)
	doc := shown.Parser().Parse(text.NewReader(new))
	// The shown parse and the key parse differ only in heading ids, which are
	// attributes on a node, so both find the same passages in order.
	passages := passagesOf(doc, new)
	starts := lineStarts(new)
	items, compared := plan(oldSide, newSide)
	written := make([]Passage, len(items))
	tables := tablesOf(items, passages)
	commented := make([]bool, len(items))
	var oldShown []passage
	if len(oldSide.keys) > 0 {
		oldShown = passagesOf(shown.Parser().Parse(text.NewReader(old)), old)
	}
	for i, it := range items {
		if it.block < 0 {
			struck := oldSide.struck(it.old)
			written[i] = Passage{
				HTML:    template.HTML(fmt.Sprintf(changedHTML, "") + struck + "</div>\n"),
				Body:    template.HTML(struck),
				Changed: true,
				Table:   tables[i],
			}
			continue
		}
		ps := passages[it.block]
		body := strings.TrimSuffix(ps.render(shown.Renderer(), new, true), "\n")
		first, last := blockRange(ps.node, starts)
		lines := ""
		if first > 0 {
			lines = fmt.Sprintf(` data-lines="%d-%d"`, first, last)
		}
		// The colgroup goes in after words are marked, so the comparison
		// never reads it. A new longest cell changes every row's widths, and
		// would otherwise mark every row as changed.
		var open, inner string
		switch {
		case !it.changed:
			open, inner = fmt.Sprintf(keptHTML, lines), ps.withCols(body)
		case it.paired && !isHTMLBlock(ps.node) && !isHTMLBlock(oldSide.blocks[it.old[0]]):
			was := strings.TrimSuffix(oldShown[it.old[0]].render(shown.Renderer(), old, true), "\n")
			if marked, ok := markWords(was, body); ok {
				open, inner = fmt.Sprintf(changedHTML, lines), ps.withCols(marked)
				break
			}
			open, inner = fmt.Sprintf(changedHTML, lines), oldSide.struck(it.old)+whole(ps.node, ps.withCols(body))
		default:
			open, inner = fmt.Sprintf(changedHTML, lines), oldSide.struck(it.old)+whole(ps.node, ps.withCols(body))
		}
		written[i] = Passage{
			HTML:    template.HTML(open + inner + "</div>\n"),
			Body:    template.HTML(inner),
			First:   first,
			Last:    last,
			Changed: it.changed,
			Table:   tables[i],
		}
		if first > 0 {
			_, commented[i] = p.Commented[[2]int{first, last}]
		}
	}
	var visible []bool
	if p.Fold && compared {
		visible = shownItems(items, passages, commented)
	}
	var parts []Part
	for i := 0; i < len(items); {
		end := i + 1
		if visible != nil && !visible[i] {
			// A fold stops at a table's edge, so the box a page draws round
			// a table never holds a fold line that spans it.
			for end < len(items) && !visible[end] && tableKey(tables[end]) == tableKey(tables[i]) {
				end++
			}
		}
		if end-i < 2 {
			parts = append(parts, Part{Passage: written[i]})
		} else {
			parts = append(parts, Part{Fold: written[i:end]})
		}
		i = end
	}
	return parts
}

// tablesOf says which table each item belongs to, and nil for an item outside
// one. A removed run is no table's own, so it takes the table when the items on
// both sides of it are passages of one table, and none at a table's edge.
func tablesOf(items []item, passages []passage) []*Table {
	out := make([]*Table, len(items))
	for i, it := range items {
		if it.block >= 0 {
			out[i] = passages[it.block].ref
		}
	}
	for i, it := range items {
		if it.block >= 0 || i == 0 || i == len(items)-1 {
			continue
		}
		if before := out[i-1]; before != nil && before == out[i+1] {
			out[i] = before
		}
	}
	return out
}

// tableKey is a table's key, and zero for no table, so that the items outside
// any table compare equal to one another.
func tableKey(t *Table) int {
	if t == nil {
		return 0
	}
	return t.Key
}

// shownItems says which items a folded document shows: every changed item,
// the item on each side of it, the nearest heading at or above it, the header
// of a table with a row shown, and every item with a comment under it.
func shownItems(items []item, passages []passage, commented []bool) []bool {
	visible := make([]bool, len(items))
	heading := func(i int) bool {
		return items[i].block >= 0 && passages[items[i].block].node.Kind() == ast.KindHeading
	}
	for i, it := range items {
		if commented[i] {
			visible[i] = true
		}
		if !it.changed {
			continue
		}
		for n := max(i-1, 0); n <= min(i+1, len(items)-1); n++ {
			visible[n] = true
		}
		// A removed run is no heading of its own, so its search starts above
		// it. A changed heading names its own section.
		for n := i; n >= 0; n-- {
			if heading(n) {
				visible[n] = true
				break
			}
		}
	}
	// A row shown without its header is a row with no column names, so a shown
	// row brings its table's header, as a shown passage brings its heading.
	for i := range items {
		if !visible[i] || items[i].block < 0 || passages[items[i].block].table == nil {
			continue
		}
		table := passages[items[i].block].table
		for n := i - 1; n >= 0; n-- {
			if items[n].block < 0 {
				continue
			}
			ps := passages[items[n].block]
			if ps.table == table && ps.node.Kind() == east.KindTableHeader {
				visible[n] = true
				break
			}
		}
	}
	return visible
}

// HasBlocks reports whether a document holds any block, by the rule Document
// uses to decide that an old side marks nothing. A file holding only
// whitespace or link reference definitions has none, as an empty one does.
func HasBlocks(source []byte) bool {
	doc := keyMarkdown().Parser().Parse(text.NewReader(source))
	return len(topLevel(doc)) > 0
}

// whole writes a new passage that replaced no one passage, tinted as a whole.
// A block of raw HTML renders as a placeholder sentence, which is not new text,
// so it is left untinted.
func whole(n ast.Node, body string) string {
	if isHTMLBlock(n) {
		return body
	}
	return wholeHTML + body + "</ins>"
}

// isHTMLBlock reports whether a passage is a block of raw HTML, which renders
// as the same placeholder whatever it holds, so its words are never compared.
func isHTMLBlock(n ast.Node) bool {
	return n.Kind() == ast.KindHTMLBlock
}

// struck writes the text of each old passage a change replaced, struck
// through, one del element each. A block of raw HTML is struck as its source,
// line by line, since that is what changed.
func (s side) struck(old []int) string {
	var b strings.Builder
	for _, k := range old {
		n := s.blocks[k]
		if isHTMLBlock(n) {
			b.WriteString(oldHTML + "<code>" + htmlSource(s.source, n.(*ast.HTMLBlock)) + "</code></del>\n")
			continue
		}
		b.WriteString(oldHTML + plainText(s.source, n) + "</del>\n")
	}
	return b.String()
}

// htmlSource is a block of raw HTML's source, escaped, with its lines kept.
func htmlSource(source []byte, n *ast.HTMLBlock) string {
	var b strings.Builder
	w := bufio.NewWriter(&b)
	writeLines(w, source, n.Lines())
	// goldmark keeps the closing line of HTML block types 1 to 5 out of
	// Lines, as plainText says.
	if n.HasClosure() {
		ghtml.DefaultWriter.RawWrite(w, n.ClosureLine.Value(source))
	}
	w.Flush()
	return strings.TrimRight(b.String(), "\n")
}

// side is one version of a document, cut into its top-level blocks, each with
// its key.
type side struct {
	source []byte
	blocks []ast.Node
	keys   []string
}

// keyed parses a document with the key's own goldmark and keys each top-level
// block.
//
// The key is never taken from the rendering shown. goldmark numbers a repeated
// heading's id, so a heading added above another of the same name would
// change the other's id and mark it. A link resolved into the round changes
// address with the page, and raw HTML shown is the same comment whatever it
// held. The parse is separate too, because heading ids are attributes the
// parser writes, and a renderer without them still printed them.
func keyed(source []byte) side {
	md := keyMarkdown()
	doc := md.Parser().Parse(text.NewReader(source))
	s := side{source: source}
	for _, p := range passagesOf(doc, source) {
		sum := sha256.Sum256([]byte(collapse(p.render(md.Renderer(), source, false))))
		s.blocks = append(s.blocks, p.node)
		s.keys = append(s.keys, hex.EncodeToString(sum[:]))
	}
	return s
}

// passage is one passage of a document: a top-level block, one item of a
// top-level list, or the header or one row of a top-level table.
type passage struct {
	// node is the block, the list item, or the table's header or row.
	node ast.Node
	// list is the list an item belongs to, and nil for a block.
	list *ast.List
	// number is an ordered item's number in its list.
	number int
	// table is the table a header or row belongs to, and nil otherwise.
	table *east.Table
	// cols is the colgroup of that table's rows, which is the same for every
	// passage of one table.
	cols string
	// ref is what a page is told of the table, shared by every passage of it,
	// and nil outside a table.
	ref *Table
}

// passagesOf cuts a parse into its passages. Each item of a top-level list is a
// passage of its own, so one changed item in a long list marks that item and
// the rest can fold. A top-level table is cut the same way, into its header and
// each of its rows. A nested list or table stays inside the item or quote that
// holds it.
func passagesOf(doc ast.Node, source []byte) []passage {
	var out []passage
	tables := 0
	for _, n := range topLevel(doc) {
		switch n := n.(type) {
		case *ast.List:
			number := n.Start
			for it := n.FirstChild(); it != nil; it = it.NextSibling() {
				out = append(out, passage{node: it, list: n, number: number})
				number++
			}
		case *east.Table:
			weights := columnWeights(n, source)
			tables++
			ref := &Table{Key: tables}
			for _, w := range weights {
				ref.Chars += w
			}
			cols := colgroup(weights)
			for r := n.FirstChild(); r != nil; r = r.NextSibling() {
				out = append(out, passage{node: r, table: n, cols: cols, ref: ref})
			}
		default:
			out = append(out, passage{node: n})
		}
	}
	return out
}

// minWeight and maxWeight bound how much of a column's width its longest cell
// asks for, in characters. They are guesses to correct on the stories: a column
// of one short word keeps room to read, and one long cell cannot take the whole
// table.
const (
	minWeight = 4
	maxWeight = 40
)

// cellPadding is what a cell's side padding and one border cost a column, in
// characters, added to the column's weight. A column's width is its share of
// the table, so a fixed cost per column is spread by weight unless it is part
// of the weight: without it, a narrow column's cell is left with less than its
// content. The cost is 21 pixels (10 on each side and one for a border), and
// one character, the width of a "0", measured 8.106 pixels at --t-sm (14
// pixels) with Literata loaded, in the stories and in the browser test under
// the surface's policy, so it is 2.6 characters. The colgroup's widths are
// whole percents, which rounded a 7-character column of a 1,300-pixel table
// down by 6 pixels (measured in the stories), so it is rounded up to 4 and not
// 3.
const cellPadding = 4

// columnWeights is how much of its table each column asks for, in characters:
// the length of its longest cell, kept between minWeight and maxWeight, and
// cellPadding more for the cell's own padding and border.
func columnWeights(t *east.Table, source []byte) []int {
	n := len(t.Alignments)
	weights := make([]int, n)
	for i := range weights {
		weights[i] = minWeight
	}
	for r := t.FirstChild(); r != nil; r = r.NextSibling() {
		i := 0
		for c := r.FirstChild(); c != nil && i < n; c = c.NextSibling() {
			w := utf8.RuneCountInString(html.UnescapeString(plainText(source, c)))
			weights[i] = max(weights[i], min(w, maxWeight))
			i++
		}
	}
	for i := range weights {
		weights[i] += cellPadding
	}
	return weights
}

// colgroup is the column widths of a table, written once for every row of it,
// as percentages that sum to 100 in proportion to the columns' weights.
//
// A row is a table of its own, and a browser sizes a table by its own cells, so
// without a shared colgroup a row's columns would not line up with the next
// row's. It is no part of a row's key, or a new longest cell would mark every
// row.
func colgroup(weights []int) string {
	n := len(weights)
	if n == 0 {
		return ""
	}
	total := 0
	for _, w := range weights {
		total += w
	}
	// Largest remainder, so the widths are whole numbers that sum to 100.
	widths := make([]int, n)
	left := 100
	type rest struct{ col, frac int }
	rests := make([]rest, n)
	for i, w := range weights {
		widths[i] = 100 * w / total
		left -= widths[i]
		rests[i] = rest{i, 100 * w % total}
	}
	sort.SliceStable(rests, func(a, b int) bool { return rests[a].frac > rests[b].frac })
	for i := 0; i < left; i++ {
		widths[rests[i].col]++
	}
	var b strings.Builder
	b.WriteString("<colgroup>")
	for _, w := range widths {
		fmt.Fprintf(&b, `<col width="%d%%">`, w)
	}
	b.WriteString("</colgroup>")
	return b.String()
}

// withCols writes a row's colgroup into its table. It is applied to what is
// shown, after words are marked, so a comparison never reads it.
func (p passage) withCols(body string) string {
	if p.table == nil {
		return body
	}
	return strings.Replace(body, "<table>", "<table>"+p.cols, 1)
}

// render writes a passage. An item is written as a list of one, since a
// passage's block and the comments after it are not valid inside a list, and
// goldmark writes an item alone as the li it writes inside its list. numbered
// writes an ordered item's own number as the list's start. A key leaves it
// out, so an item added near the top of a list does not mark every item
// renumbered below it, while the list element still tells a bullet from a
// number.
//
// A header or row is written as a table of one row. Rendered alone, goldmark's
// header ends with the open tag of a tbody that the table's first row would
// have filled, and the last row ends with its close tag. A header-only table
// has no tbody, so each is trimmed only where it is present.
func (p passage) render(r renderer.Renderer, source []byte, numbered bool) string {
	if p.table != nil {
		row := renderNode(r, source, p.node)
		if p.node.Kind() == east.KindTableHeader {
			return "<table>\n" + strings.TrimSuffix(row, "<tbody>\n") + "</table>\n"
		}
		return "<table>\n<tbody>\n" + strings.TrimSuffix(row, "</tbody>\n") + "</tbody>\n</table>\n"
	}
	if p.list == nil {
		return renderNode(r, source, p.node)
	}
	open, end := "<ul>\n", "</ul>\n"
	if p.list.IsOrdered() {
		open, end = "<ol>\n", "</ol>\n"
		if numbered {
			open = fmt.Sprintf("<ol start=\"%d\">\n", p.number)
		}
	}
	return open + renderNode(r, source, p.node) + end
}

// topLevel is a document's blocks: its top-level nodes, less its link
// reference definitions. A definition renders nothing, so as a block it would
// be an empty passage, and a change to one already changes the key of every
// block whose link it resolves.
func topLevel(doc ast.Node) []ast.Node {
	var out []ast.Node
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if n.Kind() != ast.KindLinkReferenceDefinition {
			out = append(out, n)
		}
	}
	return out
}

// lines is the keys as diff.Text's input: one hash to a line, every line
// ending in a newline. A key holding a code block's newlines would span lines,
// and a change on one of them would map to the wrong block. Without the final
// newline an appended block changes the last line's ending, and the block
// before it reads as replaced. A side with no blocks is empty input, where a
// lone newline would read as one empty line.
func (s side) lines() []byte {
	var b strings.Builder
	for _, k := range s.keys {
		b.WriteString(k + "\n")
	}
	return []byte(b.String())
}

// renderNode renders one node alone. No node renderer here or in goldmark
// returns an error, and a strings.Builder cannot fail a write, so there is no
// error to report.
func renderNode(r renderer.Renderer, source []byte, n ast.Node) string {
	var b strings.Builder
	_ = r.Render(&b, source, n)
	return b.String()
}

var (
	// preHTML is a pre element, whose whitespace a key keeps, since an
	// indentation change in a code block is a change.
	preHTML = regexp.MustCompile(`(?s)<pre[\s>].*?</pre>`)
	// whitespace is HTML's whitespace, which a browser collapses.
	whitespace = regexp.MustCompile(`[ \t\n\f\r]+`)
)

// collapse turns each run of whitespace outside a pre element into one space.
// goldmark writes a soft line break as a newline, so two wrappings of one
// paragraph render differently until it is collapsed.
func collapse(s string) string {
	var (
		b  strings.Builder
		at int
	)
	for _, m := range preHTML.FindAllStringIndex(s, -1) {
		b.WriteString(whitespace.ReplaceAllString(s[at:m[0]], " "))
		b.WriteString(s[m[0]:m[1]])
		at = m[1]
	}
	b.WriteString(whitespace.ReplaceAllString(s[at:], " "))
	return b.String()
}

// item is one passage of the rendering: a passage of the new side, or a
// removed run with nothing in its place.
type item struct {
	// block is the new side's passage, or -1 for a removed run.
	block int
	// changed marks the passage.
	changed bool
	// old is each old passage it replaced, by index into the old side.
	old []int
	// paired is a passage that replaced exactly one other, whose words can
	// be marked.
	paired bool
}

// plan compares two sides by their keys and says how each passage is shown,
// and whether the two were compared at all.
//
// The pairing is internal/diff's word-marking rule. A run of removed passages
// followed by as many added ones pairs one to one, and each added passage is
// marked word by word against the one it replaced. An unequal run is a
// rewrite, and pairing across it would claim to know which passage replaced
// which, so the whole run's old text goes above its first new passage and each
// new passage is tinted whole.
func plan(old, new side) ([]item, bool) {
	items := make([]item, len(new.keys))
	for i := range items {
		items[i].block = i
	}
	if len(old.keys) == 0 {
		return items, false
	}
	// diff.Whole gives every line in one hunk, or no hunk where nothing
	// moved. Past diff's line limit it gives none either, and the document
	// shows with nothing marked and nothing compared.
	r := diff.Whole(old.lines(), new.lines())
	if r.TooLarge {
		return items, false
	}
	if len(r.Hunks) == 0 {
		return items, true
	}
	items = items[:0]
	lines := r.Hunks[0].Lines
	for i := 0; i < len(lines); {
		switch lines[i].Op {
		case diff.OpContext:
			items = append(items, item{block: lines[i].New - 1})
			i++
			continue
		case diff.OpAdd:
			items = append(items, item{block: lines[i].New - 1, changed: true})
			i++
			continue
		}
		mid := run(lines, i, diff.OpRemove)
		end := run(lines, mid, diff.OpAdd)
		removed, added := lines[i:mid], lines[mid:end]
		switch {
		case len(added) == 0:
			items = append(items, item{block: -1, changed: true, old: olds(removed)})
		case len(added) == len(removed):
			for n, a := range added {
				items = append(items, item{block: a.New - 1, changed: true, old: olds(removed[n : n+1]), paired: true})
			}
		default:
			for n, a := range added {
				it := item{block: a.New - 1, changed: true}
				if n == 0 {
					it.old = olds(removed)
				}
				items = append(items, it)
			}
		}
		i = end
	}
	return items, true
}

// run is the index just past a run of one op starting at from.
func run(lines []diff.Line, from int, op diff.Op) int {
	for from < len(lines) && lines[from].Op == op {
		from++
	}
	return from
}

// olds is the old side's passage for each removed line.
func olds(removed []diff.Line) []int {
	out := make([]int, 0, len(removed))
	for _, l := range removed {
		out = append(out, l.Old-1)
	}
	return out
}

// plainText is the text a node holds without its markup, as escaped HTML with
// its whitespace collapsed.
//
// Text nodes alone miss most of it. A code block holds lines and no text
// nodes, an autolink holds its label, and an HTML block holds its source,
// which is what a changed one opens to since nothing of it is rendered. A
// task item's box is written as [ ] or [x], or ticking it would read as no
// change. A space goes before every block, so two table cells or two list
// items do not run together.
func plainText(source []byte, n ast.Node) string {
	var b strings.Builder
	w := bufio.NewWriter(&b)
	writer := ghtml.DefaultWriter
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if c.Type() == ast.TypeBlock {
			w.WriteByte(' ')
		}
		switch c := c.(type) {
		case *ast.Text:
			// A text segment still holds its backslash escapes and
			// entities, which the writer resolves before escaping, except
			// in a code span, whose text is raw.
			if c.IsRaw() {
				writer.RawWrite(w, c.Segment.Value(source))
			} else {
				writer.Write(w, c.Segment.Value(source))
			}
			if c.SoftLineBreak() || c.HardLineBreak() {
				w.WriteByte(' ')
			}
		case *ast.AutoLink:
			writer.RawWrite(w, c.Label(source))
		case *east.TaskCheckBox:
			if c.IsChecked {
				w.WriteString("[x] ")
			} else {
				w.WriteString("[ ] ")
			}
		case *ast.HTMLBlock:
			writeLines(w, source, c.Lines())
			// goldmark keeps the closing line of HTML block types 1 to 5,
			// such as a comment's -->, out of Lines. A type 6 block, such
			// as a div, has no closure, and reading ClosureLine on it
			// panicked.
			if c.HasClosure() {
				writer.RawWrite(w, c.ClosureLine.Value(source))
			}
			return ast.WalkSkipChildren, nil
		case *ast.CodeBlock, *ast.FencedCodeBlock, *frontMatter:
			writeLines(w, source, c.Lines())
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	w.Flush()
	return strings.TrimSpace(whitespace.ReplaceAllString(b.String(), " "))
}

// writeLines writes a block's source lines, escaped.
func writeLines(w *bufio.Writer, source []byte, lines *text.Segments) {
	for i := range lines.Len() {
		line := lines.At(i)
		ghtml.DefaultWriter.RawWrite(w, line.Value(source))
	}
}

// lineStarts is the byte offset each line of source starts at, so an offset
// maps to its line by a search.
func lineStarts(source []byte) []int {
	starts := []int{0}
	for i, c := range source {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}

// lineOf is the one-based line holding a byte offset.
func lineOf(starts []int, offset int) int {
	return sort.Search(len(starts), func(i int) bool { return starts[i] > offset })
}

// blockRange is the first and last source line of any content beneath a
// top-level block, or zeros for a block with none.
//
// It is read from the parse the page shows, so it cannot disagree with the
// block a reader taps. goldmark's segments leave out a fenced block's fences
// and a setext heading's underline, so a comment on either quotes only its
// text, and a thematic break or an empty fenced block has no content line and
// takes no comment.
func blockRange(n ast.Node, starts []int) (int, int) {
	first, last := 0, 0
	note := func(seg text.Segment) {
		if seg.Stop <= seg.Start {
			return
		}
		a, b := lineOf(starts, seg.Start), lineOf(starts, seg.Stop-1)
		if first == 0 || a < first {
			first = a
		}
		if b > last {
			last = b
		}
	}
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if c.Type() == ast.TypeBlock {
			lines := c.Lines()
			for i := 0; i < lines.Len(); i++ {
				note(lines.At(i))
			}
		}
		if t, ok := c.(*ast.Text); ok {
			note(t.Segment)
		}
		return ast.WalkContinue, nil
	})
	return first, last
}
