package render

import (
	"fmt"
	"strings"
	"testing"

	. "github.com/onsi/gomega"
)

// tableOf reads the table of one passage as "key/chars/cols", and "none"
// outside a table.
func tableOf(p Passage) string {
	if p.Table == nil {
		return "none"
	}
	return fmt.Sprintf("%d/%d/%d", p.Table.Key, p.Table.Chars, p.Table.Cols)
}

// shapeOf reads a document's parts as one word each: a fold is "fold" and its
// size, and a passage is its table.
func shapeOf(parts []Part) []string {
	var out []string
	for _, part := range parts {
		if len(part.Fold) > 0 {
			tables := map[string]bool{}
			for _, p := range part.Fold {
				tables[tableOf(p)] = true
			}
			out = append(out, fmt.Sprintf("fold %d in %d table", len(part.Fold), len(tables)))
			continue
		}
		out = append(out, tableOf(part.Passage))
	}
	return out
}

// A fold stops where the table changes. A run of hidden passages that spans a
// table's last rows and the paragraph after it folds the rows and shows the
// paragraph, since a piece of one is shown.
func TestDocument_tableFoldStopsAtTheEdge(t *testing.T) {
	p := testPage()
	p.Fold = true
	g := NewWithT(t)

	rows := func(head string, n int) string {
		var b strings.Builder
		b.WriteString("| " + head + " | Qty |\n|---|---|\n")
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, "| r%d | %d |\n", i, i)
		}
		return b.String()
	}
	base := "first\n\n" + rows("A", 3) + "\nmid\n\n" + rows("B", 3) + "\nq\n\nlast\n"
	changed := strings.Replace(strings.Replace(base, "first", "first!", 1), "last", "last!", 1)

	parts := Document([]byte(base), []byte(changed), p)
	g.Expect(shapeOf(parts)).To(Equal([]string{
		"none",
		"1/8/2",
		"fold 3 in 1 table",
		"none",
		"fold 4 in 1 table",
		"none",
		"none",
	}))
}

// Every passage of one table has its key, and two tables of one document have
// two keys. The weight sum is the sum of the colgroup's weights, and the
// paragraph around a table has none.
func TestDocument_tableKeys(t *testing.T) {
	g := NewWithT(t)
	wide := "| Name | Notes |\n|---|---|\n| Bolts | M6, zinc plated |\n| Nuts | Loose |\n"
	md := "intro\n\n" + stock + "\nbetween\n\n" + wide + "\n- a list\n"
	var got []string
	for _, part := range Document(nil, []byte(md), testPage()) {
		got = append(got, tableOf(part.Passage))
	}
	g.Expect(got).To(Equal([]string{
		"none",
		"1/8/2", "1/8/2", "1/8/2", "1/8/2",
		"none",
		"2/20/2", "2/20/2", "2/20/2",
		"none",
	}))
}

// A weight is capped, so a long cell asks for no more than maxWeight.
func TestDocument_tableKeysCapTheWeight(t *testing.T) {
	g := NewWithT(t)
	md := "| a | b |\n|---|---|\n| " + strings.Repeat("x", 100) + " | 2 |\n"
	parts := Document(nil, []byte(md), testPage())
	g.Expect(tableOf(parts[0].Passage)).To(Equal("1/44/2"))
}

// The column count is the table's own, not a constant.
func TestDocument_tableKeysCountTheColumns(t *testing.T) {
	g := NewWithT(t)
	md := "| a | b | c |\n|---|---|---|\n| 1 | 2 | 3 |\n"
	parts := Document(nil, []byte(md), testPage())
	g.Expect(tableOf(parts[0].Passage)).To(Equal("1/12/3"))
}

// A removed row between two rows of one table belongs to it, so the box round
// the table is not split in two by the row. A removed row at the table's end
// belongs to none.
func TestDocument_tableRemovedRowTakesItsTable(t *testing.T) {
	base := "| Item | Qty |\n|---|---|\n| a | 1 |\n| b | 2 |\n| c | 3 |\n\nafter\n"

	t.Run("between two rows", func(t *testing.T) {
		g := NewWithT(t)
		gone := strings.Replace(base, "| b | 2 |\n", "", 1)
		parts := Document([]byte(base), []byte(gone), testPage())
		g.Expect(shapeOf(parts)).To(Equal([]string{"1/8/2", "1/8/2", "1/8/2", "1/8/2", "none"}))
		g.Expect(parts[2].Passage.First).To(BeZero())
		g.Expect(parts[2].Passage.Changed).To(BeTrue())
	})

	t.Run("at the end of the table", func(t *testing.T) {
		g := NewWithT(t)
		gone := strings.Replace(base, "| c | 3 |\n", "", 1)
		parts := Document([]byte(base), []byte(gone), testPage())
		g.Expect(shapeOf(parts)).To(Equal([]string{"1/8/2", "1/8/2", "1/8/2", "none", "none"}))
		g.Expect(parts[3].Passage.First).To(BeZero())
	})
}
