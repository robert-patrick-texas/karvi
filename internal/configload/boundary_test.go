package configload

import (
	"testing"

	"github.com/robert-patrick-texas/karvi/internal/canary/canarytest"
)

// TestNoSSHLibrary: the configuration loader, and karvi-audit, which reads
// the configuration, reach no package of golang.org/x/crypto/ssh. The SSH
// library stays behind the transports and the adapters.
func TestNoSSHLibrary(t *testing.T) {
	for _, dir := range []string{".", "../../cmd/karvi-audit"} {
		canarytest.AssertNoImport(t, dir, "golang.org/x/crypto/ssh", "golang.org/x/crypto/ssh/")
	}
}
