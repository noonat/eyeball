package cli

import (
	"strings"
	"testing"

	"github.com/noonat/eyeball/internal/api"
	. "github.com/onsi/gomega"
)

func Test_printComment(t *testing.T) {
	cases := []struct {
		name string
		c    api.Comment
		want string
	}{
		{
			name: "a removed line against the previous round",
			c: api.Comment{
				ID:      7,
				Round:   3,
				Level:   "file",
				Path:    "internal/upload/worker.go",
				OldLine: 13,
				Quoted:  "}",
				Body:    "Why drop this?",
			},
			want: "\ncomment 7 on internal/upload/worker.go, removed line 13 of round 2 (round 3)\n  > }\n  Why drop this?\n",
		},
		{
			name: "a removed line against the base",
			c: api.Comment{
				ID:      8,
				Round:   3,
				Level:   "file",
				Path:    "internal/upload/worker.go",
				OldLine: 13,
				OldBase: true,
				Body:    "Why?",
			},
			want: "\ncomment 8 on internal/upload/worker.go, removed line 13 of the base (round 3)\n  Why?\n",
		},
		{
			name: "a file comment quoting a line, stored with no old line",
			c: api.Comment{
				ID:     9,
				Round:  3,
				Level:  "file",
				Path:   "internal/upload/worker.go",
				Quoted: "}",
				Body:   "Why?",
			},
			want: "\ncomment 9 on internal/upload/worker.go (round 3)\n  > }\n  Why?\n",
		},
		{
			name: "a line",
			c: api.Comment{
				ID:        10,
				Round:     1,
				Level:     "line",
				Path:      "a.go",
				StartLine: 4,
				EndLine:   4,
				Body:      "Why?",
			},
			want: "\ncomment 10 on a.go line 4 (round 1)\n  Why?\n",
		},
		{
			name: "a passage keeps every line of its quote",
			c: api.Comment{
				ID:        11,
				Round:     1,
				Level:     "passage",
				Path:      "docs/product.md",
				StartLine: 3,
				EndLine:   5,
				Quoted:    "- first\n  - second\n- third",
				Body:      "Merge these.",
			},
			want: "\ncomment 11 on docs/product.md lines 3-5 (round 1)\n  > - first\n  >   - second\n  > - third\n  Merge these.\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			var out strings.Builder
			printComment(&out, c.c)
			g.Expect(out.String()).To(Equal(c.want))
		})
	}
}
