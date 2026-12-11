package git

import (
	"strings"
	"time"

	"github.com/SwampPear/brood/backend/internal/apperr"
)

const fetchTimeout = 30 * time.Second

// HasRef answers whether a full ref, such as refs/heads/main, names a commit.
func HasRef(dir, ref string) bool {
	_, err := Run(dir, "rev-parse", "--verify", "--quiet", ref)
	return err == nil
}

// CheckBranchName refuses a name git does not take for a branch, and one starting with a dash, which git would read as an option.
func CheckBranchName(dir, name string) error {
	if _, err := Run(dir, "check-ref-format", "--branch", name); err != nil || strings.HasPrefix(name, "-") {
		return apperr.Invalidf("%q is not a name git takes for a branch.", name)
	}
	return nil
}

// Refs is the full name of every ref under the patterns, sorted by name.
func Refs(dir string, patterns ...string) ([]string, error) {
	result, err := Run(dir, append([]string{"for-each-ref", "--sort=refname", "--format=%(refname)"}, patterns...)...)
	if err != nil {
		return nil, err
	}
	return strings.Fields(result.Stdout), nil
}

// OriginHead is the branch origin's HEAD names, without the origin/ prefix.
func OriginHead(dir string) (string, error) {
	result, err := Run(dir, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(strings.TrimSpace(result.Stdout), "origin/"), nil
}

// FetchFromOrigin fetches one branch from origin, and gives up after fetchTimeout.
func FetchFromOrigin(dir, branch string) error {
	_, err := RunFor(fetchTimeout, dir, "fetch", "origin", branch)
	return err
}
