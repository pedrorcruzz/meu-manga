package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultDataDir(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}
	cases := []struct {
		goos, want string
		env        map[string]string
	}{
		{"windows", filepath.Join(`C:\Users\a\AppData\Local`, "MeuManga"), map[string]string{"LOCALAPPDATA": `C:\Users\a\AppData\Local`}},
		{"windows", filepath.Join("/h", "AppData", "Local", "MeuManga"), nil},
		{"darwin", filepath.Join("/h", "Library", "Application Support", "MeuManga"), nil},
		{"linux", filepath.Join("/x", "meumanga"), map[string]string{"XDG_DATA_HOME": "/x"}},
		{"linux", filepath.Join("/h", ".local", "share", "meumanga"), nil},
	}
	for _, c := range cases {
		if got := DefaultDataDir(c.goos, "/h", env(c.env)); got != c.want {
			t.Errorf("%s: %q, esperava %q", c.goos, got, c.want)
		}
	}
}

func TestMigrateDataDir(t *testing.T) {
	root := t.TempDir()
	oldDir := filepath.Join(root, ".meumanga")
	newDir := filepath.Join(root, "Library", "Application Support", "MeuManga")
	_ = os.MkdirAll(filepath.Join(oldDir, "verificacao", "Default"), 0o755)
	_ = os.WriteFile(filepath.Join(oldDir, "meumanga.db"), []byte("db"), 0o644)
	_ = os.WriteFile(filepath.Join(oldDir, "verificacao", "Default", "Cookies"), []byte("c"), 0o644)

	moved, err := MigrateDataDir(oldDir, newDir)
	if err != nil || !moved {
		t.Fatalf("moved=%v err=%v", moved, err)
	}
	if b, _ := os.ReadFile(filepath.Join(newDir, "meumanga.db")); string(b) != "db" {
		t.Fatal("banco não migrou")
	}
	if _, err := os.Stat(filepath.Join(newDir, "verificacao", "Default", "Cookies")); err != nil {
		t.Fatal("subpastas não migraram")
	}
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Fatal("pasta antiga ficou")
	}
	// 2ª vez: nada a fazer
	if moved, _ := MigrateDataDir(oldDir, newDir); moved {
		t.Fatal("migrou duas vezes")
	}
	// nova já existe: não mistura
	_ = os.MkdirAll(oldDir, 0o755)
	if moved, _ := MigrateDataDir(oldDir, newDir); moved {
		t.Fatal("misturou pastas")
	}
	if moved, _ := MigrateDataDir(newDir, newDir); moved {
		t.Fatal("migrou para ela mesma")
	}
}

func TestCopyTree(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "d")
	_ = os.MkdirAll(filepath.Join(src, "a"), 0o755)
	_ = os.WriteFile(filepath.Join(src, "a", "f"), []byte("x"), 0o644)
	_ = os.Symlink("host-1", filepath.Join(src, "SingletonLock"))
	if err := copyTree(src, dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a", "f")); string(b) != "x" {
		t.Fatal("arquivo não copiado")
	}
	if _, err := os.Lstat(filepath.Join(dst, "SingletonLock")); err == nil {
		t.Fatal("copiou a trava")
	}
}
