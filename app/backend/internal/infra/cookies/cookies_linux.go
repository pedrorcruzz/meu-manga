//go:build linux

package cookies

import (
	"os/exec"
	"path/filepath"
	"strings"
)

// osBrowsers lista os navegadores Chromium no Linux (~/.config).
func osBrowsers(home string) []Browser {
	cfg := filepath.Join(home, ".config")
	// Keychain = valor do atributo "application" no Secret Service (secret-tool).
	return []Browser{
		{"Google Chrome", filepath.Join(cfg, "google-chrome"), "chrome", KindChrome},
		{"Chromium", filepath.Join(cfg, "chromium"), "chromium", KindChrome},
		{"Brave", filepath.Join(cfg, "BraveSoftware", "Brave-Browser"), "brave", KindChrome},
		{"Microsoft Edge", filepath.Join(cfg, "microsoft-edge"), "chrome", KindEdge},
		{"Vivaldi", filepath.Join(cfg, "vivaldi"), "vivaldi", KindOther},
		{"Opera", filepath.Join(cfg, "opera"), "chrome", KindOpera},
	}
}

var defaultPasswordFn = secretPassword

// newDecrypter no Linux: v10 usa a senha fixa "peanuts" (sem keyring) e v11 usa a
// senha do Secret Service; os dois com PBKDF2 de 1 iteração e AES-128-CBC.
func newDecrypter(b Browser, passwordFn func(string) (string, error)) (decryptFunc, error) {
	v10, err := DeriveKey("peanuts", 1)
	if err != nil {
		return nil, err
	}
	v11 := v10
	if passwordFn != nil {
		if pw, err := passwordFn(b.Keychain); err == nil && pw != "" {
			if k, err := DeriveKey(pw, 1); err == nil {
				v11 = k
			}
		}
	}
	return func(enc []byte, meta int) ([]byte, error) {
		if detectScheme(enc) == schemeV11 {
			return DecryptCBC(enc, v11, meta)
		}
		return DecryptCBC(enc, v10, meta)
	}, nil
}

// secretPassword busca a senha "Safe Storage" no Secret Service via secret-tool.
func secretPassword(app string) (string, error) {
	out, err := exec.Command("secret-tool", "lookup", "application", app).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func isLockErr(error) bool { return false }
