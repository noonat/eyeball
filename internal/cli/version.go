package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"runtime/debug"
	"strings"

	"github.com/cockroachdb/errors"
	ucli "github.com/urfave/cli/v3"
)

// VersionJSON is what version --json prints.
type VersionJSON struct {
	// Version is the build's module version: a release such as v0.8.0, a
	// pseudo-version for a build from a checkout, "(devel)", or empty when the
	// binary records none.
	Version string `json:"version"`
	// Revision is the commit the build was made from, absent when the binary
	// records none, as for a build installed by module version.
	Revision string `json:"revision,omitempty"`
}

// versionCommand prints this build's version and revision, with no daemon.
func (a *app) versionCommand() *ucli.Command {
	return &ucli.Command{
		Name:  "version",
		Usage: "print this build's version and revision",
		Action: func(_ context.Context, cmd *ucli.Command) error {
			if cmd.Args().Present() {
				return &usageError{
					message: "version takes no arguments; unexpected: " + strings.Join(cmd.Args().Slice(), " "),
					fix:     "run eyeball version with no arguments",
				}
			}
			build := a.build()
			raw, err := json.MarshalIndent(build, "", "  ")
			if err != nil {
				return errors.Wrap(err, "encode the answer")
			}
			return a.out.emit(raw, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "eyeball %s\n", describeVersion(build.Version))
				if build.Revision != "" {
					_, _ = fmt.Fprintf(w, "revision %s\n", build.Revision)
				}
			})
		},
	}
}

// build is the running build's version and revision: those Env gives, or
// those the binary records.
func (a *app) build() VersionJSON {
	if a.env.Version != "" {
		return VersionJSON{Version: a.env.Version, Revision: a.env.Revision}
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return VersionJSON{}
	}
	build := VersionJSON{Version: info.Main.Version}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			build.Revision = setting.Value
		}
	}
	return build
}

// describeVersion is a version as text, which says so when there is none.
func describeVersion(version string) string {
	if version == "" {
		return "(unknown)"
	}
	return version
}
