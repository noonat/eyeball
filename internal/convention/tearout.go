package convention

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/cockroachdb/errors"
)

// tearoutDir is where the design tearouts live, relative to the repository root.
const tearoutDir = "docs/design"

// cssComment matches a block comment, which is not part of any declaration.
var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// TearoutPage is one page of markup, named by the file it came from.
type TearoutPage struct {
	// Name is the path, relative to the repository root.
	Name string
	// Body is the markup, unparsed.
	Body string
}

// Tearout is docs/design read once: its stylesheets and the icon list the
// stylesheet is generated from, beside the components and stylesheets under
// web/src.
type Tearout struct {
	// CSS is every stylesheet in the directory joined, with comments removed.
	CSS string
	// Icons are the names listed in icons.txt.
	Icons []string
	// AppCSS is app.css alone, with comments removed: the stylesheet the
	// surface ships, without the tearouts' own chrome.
	AppCSS string
	// Components are the React sources under web/src, in name order.
	Components []TearoutPage
	// SrcCSS is every stylesheet under web/src joined, with comments removed.
	SrcCSS string
}

// TearoutCheck is one rule over the design tearouts, named for its entry in
// docs/conventions.md.
//
// Run takes the whole directory because these rules are about agreement between
// files: a class a component uses is defined in a stylesheet somewhere.
type TearoutCheck struct {
	// Name is the rule's name, and also the directory its fixture lives in.
	Name string
	// Run reports every violation it finds.
	Run func(t Tearout) []Finding
}

// TearoutChecks is every rule this package enforces over the tearouts, sorted
// by name.
var TearoutChecks = []TearoutCheck{
	{Name: "component-classes", Run: componentClasses},
	{Name: "css-declarations", Run: cssDeclarations},
	{Name: "icons-listed", Run: iconsListed},
}

// LoadTearout reads the tearout directory under the repository root.
func LoadTearout() (Tearout, error) {
	root, err := repoRoot()
	if err != nil {
		return Tearout{}, err
	}
	out, err := ReadTearout(filepath.Join(root, tearoutDir), tearoutDir)
	if err != nil {
		return out, err
	}
	out.Components, out.SrcCSS, err = readComponents(filepath.Join(root, componentDir), componentDir)
	return out, err
}

// ReadTearout reads one directory of tearouts, naming findings under a label.
//
// A missing stylesheet or icon list is empty rather than an error, so a fixture
// supplies only the files the check it belongs to actually reads.
func ReadTearout(dir string, label string) (Tearout, error) {
	out := Tearout{}
	// Every stylesheet counts towards CSS, because a sheet trying out a
	// direction links its own beside app.css. AppCSS stays app.css alone, since
	// it is the only one that ships.
	sheets, err := filepath.Glob(filepath.Join(dir, "*.css"))
	if err != nil {
		return out, errors.Wrapf(err, "list %s", dir)
	}
	sort.Strings(sheets)
	for _, path := range sheets {
		body, err := os.ReadFile(path)
		if err != nil {
			return out, errors.Wrapf(err, "read %s", path)
		}
		css := cssComment.ReplaceAllString(string(body), "")
		out.CSS += css
		if filepath.Base(path) == "app.css" {
			out.AppCSS = css
		}
	}
	// A fixture keeps its components in a directory of that name.
	out.Components, out.SrcCSS, err = readComponents(filepath.Join(dir, "components"), filepath.ToSlash(filepath.Join(label, "components")))
	if err != nil {
		return out, err
	}
	body, err := os.ReadFile(filepath.Join(dir, "icons.txt"))
	if err != nil {
		return out, nil
	}
	for _, name := range strings.Split(strings.TrimSpace(string(body)), ",") {
		if name = strings.TrimSpace(name); name != "" {
			out.Icons = append(out.Icons, name)
		}
	}
	return out, nil
}

// TearoutFixture reads one check's fixture directory under testdata.
func TearoutFixture(check string) (Tearout, error) {
	root, err := repoRoot()
	if err != nil {
		return Tearout{}, err
	}
	dir := filepath.Join(root, "internal", "convention", "testdata", check)
	if _, err := os.Stat(dir); err != nil {
		return Tearout{}, errors.Wrapf(err, "no fixture for check %q", check)
	}
	return ReadTearout(dir, filepath.ToSlash(filepath.Join("testdata", check)))
}

// tearoutAt names a place in a tearout, as file:line.
func tearoutAt(page TearoutPage, line int) string {
	return fmt.Sprintf("%s:%d", page.Name, line)
}

// sortedSet lists a set's members in order.
func sortedSet(in map[string]struct{}) []string {
	out := make([]string, 0, len(in))
	for name := range in {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
