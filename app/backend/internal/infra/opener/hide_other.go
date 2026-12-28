//go:build !windows

package opener

import "os/exec"

func hide(*exec.Cmd) {}
