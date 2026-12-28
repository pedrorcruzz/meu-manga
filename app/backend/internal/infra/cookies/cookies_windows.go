//go:build windows

package cookies

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// osBrowsers lista os navegadores Chromium no Windows (%LOCALAPPDATA%/%APPDATA%).
func osBrowsers(home string) []Browser {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		local = filepath.Join(home, "AppData", "Local")
	}
	roaming := os.Getenv("APPDATA")
	if roaming == "" {
		roaming = filepath.Join(home, "AppData", "Roaming")
	}
	return []Browser{
		{"Brave", filepath.Join(local, "BraveSoftware", "Brave-Browser", "User Data"), "", KindChrome},
		{"Opera GX", filepath.Join(roaming, "Opera Software", "Opera GX Stable"), "", KindOpera},
		{"Opera", filepath.Join(roaming, "Opera Software", "Opera Stable"), "", KindOpera},
		{"Vivaldi", filepath.Join(local, "Vivaldi", "User Data"), "", KindOther},
		{"Google Chrome", filepath.Join(local, "Google", "Chrome", "User Data"), "", KindChrome},
		{"Microsoft Edge", filepath.Join(local, "Microsoft", "Edge", "User Data"), "", KindEdge},
		{"Chromium", filepath.Join(local, "Chromium", "User Data"), "", KindChrome},
	}
}

// no Windows a chave vem do Local State (DPAPI), não do Keychain.
var defaultPasswordFn func(string) (string, error)

// newDecrypter no Windows: a chave AES-256 fica no Local State, protegida por
// DPAPI. v10/v11 = AES-256-GCM; v20 (App-Bound) não dá pra abrir de fora; sem
// prefixo = valor legado protegido direto por DPAPI.
func newDecrypter(b Browser, _ func(string) (string, error)) (decryptFunc, error) {
	key, err := localStateKey(b.DataDir)
	if err != nil {
		return nil, err
	}
	return func(enc []byte, meta int) ([]byte, error) {
		switch detectScheme(enc) {
		case schemeV10, schemeV11:
			return DecryptGCM(enc, key, meta)
		case schemeV20:
			return nil, ErrAppBound
		case schemePlain:
			return enc, nil
		}
		return dpapiDecrypt(enc)
	}, nil
}

func localStateKey(dataDir string) ([]byte, error) {
	data, err := os.ReadFile(filepath.Join(dataDir, "Local State"))
	if err != nil {
		return nil, errNoKey
	}
	var ls struct {
		OSCrypt struct {
			EncryptedKey string `json:"encrypted_key"`
		} `json:"os_crypt"`
	}
	if err := json.Unmarshal(data, &ls); err != nil || ls.OSCrypt.EncryptedKey == "" {
		return nil, errNoKey
	}
	raw, err := base64.StdEncoding.DecodeString(ls.OSCrypt.EncryptedKey)
	if err != nil || len(raw) < 5 || string(raw[:5]) != "DPAPI" {
		return nil, errNoKey
	}
	return dpapiDecrypt(raw[5:])
}

// isLockErr: o Chromium aberto segura o arquivo Cookies com compartilhamento
// exclusivo (ERROR_SHARING_VIOLATION / ERROR_LOCK_VIOLATION).
func isLockErr(err error) bool {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno == 32 || errno == 33
	}
	return false
}

var (
	crypt32           = syscall.NewLazyDLL("crypt32.dll")
	procUnprotectData = crypt32.NewProc("CryptUnprotectData")
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	procLocalFree     = kernel32.NewProc("LocalFree")
)

type dataBlob struct {
	cbData uint32
	pbData *byte
}

// dpapiDecrypt chama CryptUnprotectData (crypt32.dll).
func dpapiDecrypt(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errNoKey
	}
	in := dataBlob{cbData: uint32(len(data)), pbData: &data[0]}
	var out dataBlob
	r, _, err := procUnprotectData.Call(
		uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&out)),
	)
	if r == 0 {
		return nil, err
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(out.pbData)))
	res := make([]byte, out.cbData)
	copy(res, unsafe.Slice(out.pbData, out.cbData))
	return res, nil
}
