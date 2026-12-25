package api

import "fmt"

// RemovedLine says which removed row a comment was made on. A removed row is
// numbered on the left side of the comparison, which is the review's base or
// the round before the comment's, so the words name that side. round is the
// number of the round the comment was written on, and a previous-round
// comparison reads the file of the round before it.
//
// Every place that names a removed-line comment calls this, so the card, the
// answered section and the agent's printout agree on the words.
func RemovedLine(oldLine int, base bool, round int) string {
	if base {
		return fmt.Sprintf("removed line %d of the base", oldLine)
	}
	return fmt.Sprintf("removed line %d of round %d", oldLine, round-1)
}
