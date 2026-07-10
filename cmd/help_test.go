package cmd

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

var updateGolden = flag.Bool("update", false, "regenerate golden help-output fixtures")

const helpGoldenDir = "testdata/help"

// commandFileName maps a command's full path (e.g. "repolab config repo add")
// to a filesystem-safe golden file name.
func commandFileName(c *cobra.Command) string {
	return strings.ReplaceAll(c.CommandPath(), " ", "_") + ".golden"
}

// collectVisibleCommands walks the full cobra command tree rooted at c,
// appending every non-hidden command (c included) in depth-first order.
func collectVisibleCommands(c *cobra.Command, out *[]*cobra.Command) {
	*out = append(*out, c)
	for _, sub := range c.Commands() {
		if sub.Hidden {
			continue
		}
		collectVisibleCommands(sub, out)
	}
}

// TestHelpOutputGolden renders `--help` for every command in the tree and
// diffs it against a golden fixture. Run with -update to regenerate fixtures
// after an intentional CLI shape change (see §V18 in SPEC.md).
func TestHelpOutputGolden(t *testing.T) {
	// Mirror what cobra wires up on a real `repolab ... --help` invocation
	// (see (*Command).ExecuteC), since we call Help() directly instead of
	// going through Execute().
	rootCmd.InitDefaultHelpCmd()
	rootCmd.InitDefaultCompletionCmd()

	var cmds []*cobra.Command
	collectVisibleCommands(rootCmd, &cmds)

	if *updateGolden {
		if err := os.MkdirAll(helpGoldenDir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", helpGoldenDir, err)
		}
	}

	seen := make(map[string]string)
	for _, c := range cmds {
		name := commandFileName(c)
		if prev, ok := seen[name]; ok {
			t.Fatalf("golden name collision %q between %q and %q", name, prev, c.CommandPath())
		}
		seen[name] = c.CommandPath()

		t.Run(c.CommandPath(), func(t *testing.T) {
			// Match the flag/version init a real --help invocation triggers
			// on the matched command node (see (*Command).execute).
			c.InitDefaultHelpFlag()
			c.InitDefaultVersionFlag()

			var buf bytes.Buffer
			c.SetOut(&buf)
			c.SetErr(&buf)
			if err := c.Help(); err != nil {
				t.Fatalf("Help(): %v", err)
			}
			got := buf.Bytes()

			goldenPath := filepath.Join(helpGoldenDir, name)

			if *updateGolden {
				if err := os.WriteFile(goldenPath, got, 0o644); err != nil {
					t.Fatalf("write golden %s: %v", goldenPath, err)
				}
				return
			}

			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("read golden %s: %v (run `go test ./cmd/... -run TestHelpOutputGolden -update` to generate)", goldenPath, err)
			}
			if !bytes.Equal(want, got) {
				t.Errorf("help output for %q does not match golden %s\n--- want ---\n%s\n--- got ---\n%s",
					c.CommandPath(), goldenPath, want, got)
			}
		})
	}
}
