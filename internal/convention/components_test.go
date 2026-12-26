package convention

import (
	"testing"

	. "github.com/onsi/gomega"
)

func Test_componentClassesFlagsExactly(t *testing.T) {
	g := NewWithT(t)
	tear, err := TearoutFixture("component-classes")
	g.Expect(err).NotTo(HaveOccurred())

	// chrome is defined only by the fixture's tearout.css, which a story
	// may use and a component may not. A name built from ${tone} is not read, and
	// the literal words around it are.
	var what []string
	for _, f := range componentClasses(tear) {
		what = append(what, f.At+" "+f.What)
	}
	g.Expect(what).To(ConsistOf(
		"testdata/component-classes/components/Bad.stories.tsx:1 class .also-undefined is used in a component but no stylesheet it may use defines it",
		"testdata/component-classes/components/Bad.tsx:3 class .chrome is used in a component but no stylesheet it may use defines it",
		"testdata/component-classes/components/Bad.tsx:4 class .missing-in-template is used in a component but no stylesheet it may use defines it",
		"testdata/component-classes/components/Bad.tsx:5 class .missing-in-cx is used in a component but no stylesheet it may use defines it",
		"testdata/component-classes/components/Bad.tsx:6 class .undefined-anywhere is used in a component but no stylesheet it may use defines it",
	))
}
