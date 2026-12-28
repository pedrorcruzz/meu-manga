package cookies

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildUA(t *testing.T) {
	cases := []struct {
		goos    string
		kind    Kind
		version string
		want    string
	}{
		{"windows", KindChrome, "143.0.7499.170", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36"},
		{"linux", KindChrome, "133.1.75.181", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/133.0.0.0 Safari/537.36"},
		{"darwin", KindEdge, "134.0.3124.83", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36 Edg/134.0.0.0"},
		{"windows", KindOpera, "120.0.5543.61", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36 OPR/120.0.0.0"},
		{"windows", KindOther, "7.1.3570.39", ""},
		{"windows", KindChrome, "", ""},
		{"windows", KindChrome, "lixo", ""},
	}
	for _, c := range cases {
		if got := BuildUA(c.goos, c.kind, c.version); got != c.want {
			t.Errorf("BuildUA(%s,%d,%q)\n got  %q\n want %q", c.goos, c.kind, c.version, got, c.want)
		}
	}
}

func TestDefaultUAPerOS(t *testing.T) {
	for goos, token := range map[string]string{"windows": "Windows NT", "darwin": "Macintosh", "linux": "X11; Linux"} {
		if ua := DefaultUA(goos); !strings.Contains(ua, token) {
			t.Errorf("%s: %q", goos, ua)
		}
	}
}

func TestReadVersion(t *testing.T) {
	dir := t.TempDir()
	if readVersion(dir) != "" {
		t.Fatal("sem arquivo deveria ser vazio")
	}
	os.WriteFile(filepath.Join(dir, "Last Version"), []byte("143.0.1\n"), 0o644)
	if v := readVersion(dir); v != "143.0.1" {
		t.Fatalf("got %q", v)
	}
}
