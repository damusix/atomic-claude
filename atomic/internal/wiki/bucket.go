package wiki

import (
	"fmt"
	"strings"
)

// validateBucketName requires a safe single path segment: the name becomes a
// directory component under the realm root. It backs up the CLI scanner's own
// dash-token rejection and covers programmatic callers that bypass the CLI.
func validateBucketName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("bucket: name must not be empty")
	}
	if strings.HasPrefix(name, "-") {
		return fmt.Errorf("bucket: name %q must not begin with %q", name, "-")
	}
	if strings.ContainsAny(name, "/\\") {
		return fmt.Errorf("bucket: name %q must not contain a path separator", name)
	}
	if name == "." || name == ".." {
		return fmt.Errorf("bucket: name %q is not a valid path segment", name)
	}
	if strings.EqualFold(name, "wiki") || strings.EqualFold(name, "index.md") {
		return fmt.Errorf("bucket: name %q is reserved", name)
	}
	return nil
}
