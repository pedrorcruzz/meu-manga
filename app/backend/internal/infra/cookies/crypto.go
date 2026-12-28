package cookies

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha1"
	"errors"
)

// domainHashPrefix é o SHA256 do host que o Chromium prefixa no valor
// descriptografado a partir da versão 24 do banco de cookies (meta.version).
const domainHashPrefix = 32

// hashPrefixMetaVersion é a primeira versão do banco que prefixa o hash do domínio.
const hashPrefixMetaVersion = 24

// errNoKey indica que não foi possível obter a chave de criptografia do navegador.
var errNoKey = errors.New("cookie encryption key unavailable")

// ErrAppBound indica um cookie com criptografia "App-Bound" (prefixo v20), usada
// pelo Chrome 127+ e pelo Edge no Windows. Só o próprio navegador (com o serviço de
// elevação dele) consegue abrir; outro programa não lê sem privilégio de admin.
var ErrAppBound = errors.New("cookie uses app-bound encryption (v20)")

// scheme identifica o esquema de criptografia de um encrypted_value do Chromium.
type scheme string

const (
	schemePlain   scheme = "plain"
	schemeV10     scheme = "v10"
	schemeV11     scheme = "v11"
	schemeV20     scheme = "v20"
	schemeUnknown scheme = "unknown"
)

// detectScheme lê o prefixo de versão do valor criptografado.
func detectScheme(enc []byte) scheme {
	if len(enc) == 0 {
		return schemePlain
	}
	if len(enc) < 3 {
		return schemeUnknown
	}
	switch string(enc[:3]) {
	case "v10":
		return schemeV10
	case "v11":
		return schemeV11
	case "v20":
		return schemeV20
	}
	return schemeUnknown
}

// stripHashPrefix remove o hash do domínio quando o banco o grava (meta >= 24).
func stripHashPrefix(out []byte, metaVersion int) []byte {
	if metaVersion >= hashPrefixMetaVersion && len(out) >= domainHashPrefix {
		return out[domainHashPrefix:]
	}
	return out
}

// DeriveKey reproduz a derivação de chave do Chromium (PBKDF2-SHA1, saltysalt).
// iterations = 1003 no macOS, 1 no Linux.
func DeriveKey(password string, iterations int) ([]byte, error) {
	return pbkdf2.Key(sha1.New, password, []byte("saltysalt"), iterations, 16)
}

// DecryptCBC descriptografa um valor de cookie AES-128-CBC (prefixos v10/v11 do
// Chromium no macOS e Linux), removendo o hash do domínio se metaVersion >= 24.
func DecryptCBC(encrypted, key []byte, metaVersion int) ([]byte, error) {
	switch detectScheme(encrypted) {
	case schemeV10, schemeV11:
	case schemeV20:
		return nil, ErrAppBound
	default:
		// valor em texto puro (cookie não criptografado)
		return encrypted, nil
	}
	body := encrypted[3:]
	if len(body) == 0 || len(body)%aes.BlockSize != 0 {
		return nil, errors.New("invalid ciphertext length")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	iv := []byte("                ") // 16 espaços
	out := make([]byte, len(body))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, body)

	out, err = pkcs7Unpad(out, aes.BlockSize)
	if err != nil {
		return nil, err
	}
	return stripHashPrefix(out, metaVersion), nil
}

// DecryptGCM descriptografa um valor v10/v11 do Windows (AES-256-GCM, nonce de
// 12 bytes logo após o prefixo).
func DecryptGCM(encrypted, key []byte, metaVersion int) ([]byte, error) {
	if len(encrypted) < 3+12+16 {
		return nil, errors.New("invalid ciphertext length")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	out, err := gcm.Open(nil, encrypted[3:15], encrypted[15:], nil)
	if err != nil {
		return nil, err
	}
	return stripHashPrefix(out, metaVersion), nil
}

func pkcs7Unpad(b []byte, blockSize int) ([]byte, error) {
	n := len(b)
	if n == 0 || n%blockSize != 0 {
		return nil, errors.New("invalid padding")
	}
	pad := int(b[n-1])
	if pad == 0 || pad > blockSize || pad > n {
		return nil, errors.New("invalid padding size")
	}
	return b[:n-pad], nil
}
