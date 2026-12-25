// Package render turns a capture into what the reviewer reads: markdown as a
// document, code as a highlighted diff, and the templates around both.
//
// Highlighting happens here rather than in the browser, because the server has
// already parsed the file and shipping a second parser to a phone to re-derive
// the same answer buys nothing.
//
// A document is untrusted, since an agent wrote it. Raw HTML is never
// rendered. Links, autolinks and images go through an allowlist rather than
// goldmark's denylist: http, https and mailto as written, a fragment alone,
// and a relative or root-relative path resolved against the document's
// directory, through capture.CleanPath, to the address the caller writes for
// it. A path cleaning to the project's root goes to the root, which CleanPath
// refuses. A fragment alone is kept only on a page writing heading ids, and
// goes to the document's own page elsewhere. Anything else renders as its
// text, with no a element.
//
// What changed in a document is marked passage by passage. A passage is a
// top-level block, one item of a top-level list, which is written as a list of
// one in its own block, or the header or one row of a top-level table, which is
// written as a table of one row. Each is keyed by a parse and a rendering of
// its own, with heading ids off, raw HTML and destinations written as the
// source has them, an ordered item's number left out, and whitespace collapsed
// outside pre, then hashed one to a line for the line diff. The pairing is
// internal/diff's word-marking rule: equal runs pair one to one, and a passage
// that replaced exactly one other with the same block structure has its changed
// words marked in place, with ins and del, by the tokens a changed code line
// uses. Everything else is a rewrite: an unequal run's old text is struck
// through above its first new passage and each new passage is tinted whole, and
// a removal with nothing in its place is its old text struck through. Nothing
// is marked when the old side has no passages.
//
// A row's table carries the colgroup of its whole table, so the columns of its
// rows line up in a fixed layout. Each passage of a table also carries the
// table's key and the sum of its column weights, so a page can draw one box
// around the table and size it. A column's weight is its longest cell in
// characters, capped at maxWeight, plus cellPadding, which was sized on one
// "0" measuring 8.106 pixels at --t-sm with Literata loaded. A removed run
// between two passages of one table belongs to it. The colgroup is written after words are
// marked and is not in the key, so a new longest cell marks only its own row.
// Alignment is in the key, so a change to it marks every row.
//
// A review page's card folds a document to what changed: each changed passage,
// the nearest heading at or above it, one passage on each side, and every
// passage with a comment stay, as does the header of a table with a row shown.
// Every other run of two or more folds into a details element that opens in
// place, and a fold stops at a table's edge, so it never holds passages of two
// tables or of a table and what is outside it.
//
// Front matter is one block, shown as YAML in a code block with both of its
// delimiters. It is front matter only when the document's first line is ---
// and a later line is ---. Otherwise the first --- is the rule goldmark makes
// of it.
package render
