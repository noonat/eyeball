package api

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestRemovedLine(t *testing.T) {
	cases := []struct {
		name    string
		oldLine int
		base    bool
		round   int
		want    string
	}{
		{
			name:    "the previous round",
			oldLine: 13,
			round:   3,
			want:    "removed line 13 of round 2",
		},
		{
			name:    "the base",
			oldLine: 13,
			base:    true,
			round:   3,
			want:    "removed line 13 of the base",
		},
		{
			name:    "the base from a first round",
			oldLine: 2,
			base:    true,
			round:   1,
			want:    "removed line 2 of the base",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(RemovedLine(c.oldLine, c.base, c.round)).To(Equal(c.want))
		})
	}
}
