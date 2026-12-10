package fragments

import (
	"os/exec"
	"strings"
	"testing"
)

// TestFragmentsDoNotImportPartials guards the package direction:
// pkg/ui/partials and pkg/ui/pages import fragment packages (to spread a
// fragment's LoadAttrs, or reuse a domain helper), so a fragment package
// importing partials -- even transitively -- is an import cycle waiting to
// happen the moment partials needs that fragment. Shared UI belongs in
// pkg/ui/components; domain helpers belong in their fragment package.
func TestFragmentsDoNotImportPartials(t *testing.T) {
	const partials = "echo.go.dev/pkg/ui/partials"

	out, err := exec.Command("go", "list", "-f", "{{.ImportPath}}{{range .Deps}} {{.}}{{end}}", "./...").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		for _, dep := range fields[1:] {
			if dep == partials {
				t.Errorf("%s depends on %s", fields[0], partials)
				break
			}
		}
	}
}
