package collect

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/boykush/livt/internal/automation"
	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/designref"
)

// Changed reports whether the diff between two revisions adds or removes a
// line holding a marker — the only change that can alter what a report says.
// A domain rule renamed where it stands changes its line too, so the new name
// asks for a walk as a new rule would. A rename or a line that merely moved
// produces neither, and a deleted file shows its marker lines as removals, so
// one question covers both.
func Changed(root, base, head string) (bool, error) {
	out, err := exec.Command("git", "-C", root, "diff", "--name-only", "-G", strings.Join([]string{automation.Marker, codification.Marker, designref.Marker}, "|"), base, head).Output()
	if err != nil {
		return false, fmt.Errorf("git diff %s %s: %w%s", base, head, err, gitMessage(err))
	}
	return strings.TrimSpace(string(out)) != "", nil
}

// gitMessage surfaces git's own words: "unknown revision" is the reason the
// caller needs, and the exec error alone does not carry it.
func gitMessage(err error) string {
	var exit *exec.ExitError
	if errors.As(err, &exit) && len(exit.Stderr) > 0 {
		return ": " + strings.TrimSpace(string(exit.Stderr))
	}
	return ""
}
