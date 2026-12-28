package opener

import (
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	for goos, want := range map[string]string{"windows": "rundll32", "darwin": "open", "linux": "xdg-open"} {
		cmd := command(goos, "http://localhost:8080")
		if !strings.HasSuffix(cmd.Args[0], want) || cmd.Args[len(cmd.Args)-1] != "http://localhost:8080" {
			t.Errorf("%s: %v", goos, cmd.Args)
		}
	}
}
