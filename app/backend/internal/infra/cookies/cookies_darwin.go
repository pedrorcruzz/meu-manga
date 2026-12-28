//go:build darwin

package cookies

import (
	"os/exec"
	"path/filepath"
	"strings"
)

// osBrowsers lista os navegadores Chromium no macOS.
func osBrowsers(home string) []Browser {
	base := filepath.Join(home, "Library", "Application Support")
	return []Browser{
		{"Dia", filepath.Join(base, "Dia", "User Data"), "Dia Safe Storage", KindOther},
		{"Google Chrome", filepath.Join(base, "Google", "Chrome"), "Chrome Safe Storage", KindChrome},
		{"Brave", filepath.Join(base, "BraveSoftware", "Brave-Browser"), "Brave Safe Storage", KindChrome},
		{"Microsoft Edge", filepath.Join(base, "Microsoft Edge"), "Microsoft Edge Safe Storage", KindEdge},
		{"Vivaldi", filepath.Join(base, "Vivaldi"), "Vivaldi Safe Storage", KindOther},
		{"Opera", filepath.Join(base, "com.operasoftware.Opera"), "Opera Safe Storage", KindOpera},
		{"Opera GX", filepath.Join(base, "com.operasoftware.OperaGX"), "Opera Safe Storage", KindOpera},
		{"Arc", filepath.Join(base, "Arc", "User Data"), "Arc", KindChrome},
		{"Chromium", filepath.Join(base, "Chromium"), "Chromium Safe Storage", KindChrome},
	}
}

var defaultPasswordFn = keychainPassword

// newDecrypter deriva a chave AES a partir da senha do Keychain (PBKDF2, 1003
// iterações); os valores v10 são AES-128-CBC.
func newDecrypter(b Browser, passwordFn func(string) (string, error)) (decryptFunc, error) {
	pw, err := passwordFn(b.Keychain)
	if err != nil || pw == "" {
		return nil, errNoKey
	}
	key, err := DeriveKey(pw, 1003)
	if err != nil {
		return nil, err
	}
	return func(enc []byte, meta int) ([]byte, error) { return DecryptCBC(enc, key, meta) }, nil
}

// keychainPassword lê a senha "Safe Storage" do Keychain do macOS.
func keychainPassword(service string) (string, error) {
	out, err := exec.Command("security", "find-generic-password", "-s", service, "-w").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func isLockErr(error) bool { return false }
