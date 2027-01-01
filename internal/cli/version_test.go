package cli

import (
	"testing"

	. "github.com/onsi/gomega"
)

// versionRevision is the revision the version tests give the build.
const versionRevision = "4b75aae425da5f0e8c1d2b3a4f5e6d7c8b9a0f1e"

// runVersion runs version with the given build version and revision, against
// no daemon: version needs none, and EYEBALL_NO_START is set.
func runVersion(t *testing.T, version, revision string, args ...string) result {
	t.Helper()
	env := testEnv(statePaths(NewWithT(t), t), t.TempDir())
	env.Version = version
	env.Revision = revision
	return runEnv(t, env, args...)
}

func TestRun_version(t *testing.T) {
	g := NewWithT(t)

	res := runVersion(t, "v0.8.0", versionRevision, "version")

	g.Expect(res.code).To(BeZero(), res.stderr)
	g.Expect(res.stderr).To(BeEmpty())
	g.Expect(res.stdout).To(Equal("eyeball v0.8.0\nrevision " + versionRevision + "\n"))
}

func TestRun_versionFormat(t *testing.T) {
	g := NewWithT(t)

	res := runVersion(t, "v0.8.0", versionRevision, "version", "--format", "{{.version}} {{.revision}}")

	g.Expect(res.code).To(BeZero(), res.stderr)
	g.Expect(res.stdout).To(Equal("v0.8.0 " + versionRevision + "\n"))
}

func TestRun_versionJSON(t *testing.T) {
	g := NewWithT(t)

	res := runVersion(t, "v0.8.0", versionRevision, "version", "--json")

	g.Expect(res.code).To(BeZero(), res.stderr)
	g.Expect(res.stdout).To(Equal("{\n  \"version\": \"v0.8.0\",\n  \"revision\": \"" + versionRevision + "\"\n}\n"))
}

func TestRun_versionNoRevision(t *testing.T) {
	g := NewWithT(t)

	// A build installed by module version records no revision.
	res := runVersion(t, "v0.8.0", "", "version")
	g.Expect(res.code).To(BeZero(), res.stderr)
	g.Expect(res.stdout).To(Equal("eyeball v0.8.0\n"))

	res = runVersion(t, "v0.8.0", "", "version", "--json")
	g.Expect(res.code).To(BeZero(), res.stderr)
	g.Expect(res.stdout).To(Equal("{\n  \"version\": \"v0.8.0\"\n}\n"))
}

func TestRun_versionReadsBinary(t *testing.T) {
	g := NewWithT(t)

	// With no version given, the test binary's own build info answers: a
	// "(devel)" version, with a revision only when the build stamped one.
	res := runVersion(t, "", "", "version")

	g.Expect(res.code).To(BeZero(), res.stderr)
	g.Expect(res.stdout).To(HavePrefix("eyeball (devel)\n"))
}
func TestRun_versionRefusesArguments(t *testing.T) {
	g := NewWithT(t)

	res := runVersion(t, "v0.8.0", versionRevision, "version", "extra")

	g.Expect(res.code).To(Equal(1))
	g.Expect(res.stdout).To(BeEmpty())
	g.Expect(res.stderr).To(ContainSubstring("version takes no arguments; unexpected: extra"))
	g.Expect(res.stderr).To(ContainSubstring("fix: "))
}
