//go:build !windows

package browser

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// profileInUse: o Chromium mantém o link SingletonLock ("host-pid") no perfil
// enquanto está aberto. Um link de um processo que já morreu não conta.
func profileInUse(profileDir string) bool {
	target, err := os.Readlink(filepath.Join(profileDir, "SingletonLock"))
	if err != nil {
		return false
	}
	i := strings.LastIndex(target, "-")
	pid, err := strconv.Atoi(target[i+1:])
	if err != nil || pid <= 0 {
		return true
	}
	return syscall.Kill(pid, 0) == nil
}

// closeProcesses manda SIGTERM (fecha normal, grava os cookies) ou SIGKILL para
// o processo principal de cada navegador que usa o perfil.
func closeProcesses(profileDir string, force bool) {
	out, err := exec.Command("ps", "-axo", "pid=,args=").Output()
	if err != nil {
		return
	}
	sig := syscall.SIGTERM
	if force {
		sig = syscall.SIGKILL
	}
	needle := "--user-data-dir=" + profileDir
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		pidStr, args, ok := strings.Cut(line, " ")
		if !ok || !strings.Contains(args, needle) {
			continue
		}
		// só o processo principal (os auxiliares têm --type=…), exceto ao forçar
		if !force && strings.Contains(args, "--type=") {
			continue
		}
		if pid, err := strconv.Atoi(pidStr); err == nil {
			_ = syscall.Kill(pid, sig)
		}
	}
}
