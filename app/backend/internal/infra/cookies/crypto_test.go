package cookies

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"testing"
)

// encryptCBC reproduz o que o Chromium grava (v10 + AES-128-CBC + PKCS#7).
func encryptCBC(t *testing.T, plain, key []byte) []byte {
	t.Helper()
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	buf := append(append([]byte{}, plain...), bytes.Repeat([]byte{byte(pad)}, pad)...)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, len(buf))
	cipher.NewCBCEncrypter(block, []byte("                ")).CryptBlocks(out, buf)
	return append([]byte("v10"), out...)
}

func encryptGCM(t *testing.T, plain, key []byte) []byte {
	t.Helper()
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	nonce := bytes.Repeat([]byte{7}, 12)
	return append(append([]byte("v10"), nonce...), gcm.Seal(nil, nonce, plain, nil)...)
}

func TestDecryptCBC_HashPrefixOnlyFromMeta24(t *testing.T) {
	key, _ := DeriveKey("senha", 1003)
	hash := bytes.Repeat([]byte{'h'}, 32)
	value := []byte("abcdefghijklmnopqrstuvwxyz0123456789-cf-clearance") // > 32 bytes

	got, err := DecryptCBC(encryptCBC(t, append(hash, value...), key), key, 24)
	if err != nil || !bytes.Equal(got, value) {
		t.Fatalf("meta 24: got %q, %v", got, err)
	}
	// banco antigo (meta 23): não tem prefixo — não pode cortar o valor
	got, err = DecryptCBC(encryptCBC(t, value, key), key, 23)
	if err != nil || !bytes.Equal(got, value) {
		t.Fatalf("meta 23: got %q, %v", got, err)
	}
}

func TestDecryptCBC_PlainAndAppBound(t *testing.T) {
	got, err := DecryptCBC([]byte("texto"), nil, 24)
	if err != nil || string(got) != "texto" {
		t.Fatalf("plain: %q %v", got, err)
	}
	if _, err := DecryptCBC([]byte("v20xxxxxxxxxxxxxxxx"), nil, 24); !errors.Is(err, ErrAppBound) {
		t.Fatalf("v20: want ErrAppBound, got %v", err)
	}
	if _, err := DecryptCBC([]byte("v10abc"), make([]byte, 16), 24); err == nil {
		t.Fatal("tamanho inválido deveria falhar")
	}
}

func TestDecryptGCM(t *testing.T) {
	key := bytes.Repeat([]byte{1}, 32)
	hash := bytes.Repeat([]byte{'h'}, 32)
	got, err := DecryptGCM(encryptGCM(t, append(hash, []byte("valor")...), key), key, 24)
	if err != nil || string(got) != "valor" {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := DecryptGCM([]byte("v10curto"), key, 24); err == nil {
		t.Fatal("curto deveria falhar")
	}
}

func TestDetectScheme(t *testing.T) {
	cases := map[string]scheme{"": schemePlain, "v1": schemeUnknown, "v10a": schemeV10, "v11a": schemeV11, "v20a": schemeV20, "xyz": schemeUnknown}
	for in, want := range cases {
		if got := detectScheme([]byte(in)); got != want {
			t.Errorf("%q: got %s want %s", in, got, want)
		}
	}
}

func TestPkcs7Unpad(t *testing.T) {
	if _, err := pkcs7Unpad(nil, 16); err == nil {
		t.Error("vazio")
	}
	bad := bytes.Repeat([]byte{0}, 16)
	if _, err := pkcs7Unpad(bad, 16); err == nil {
		t.Error("pad 0")
	}
}
