package browser

import "testing"

func TestUAMetadata(t *testing.T) {
	mac := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"
	m := uaMetadata(mac)
	if m == nil || m.Platform != "macOS" || len(m.Brands) != 3 || m.Brands[2].Brand != "Google Chrome" || m.Brands[2].Version != "128" {
		t.Fatalf("mac: %+v", m)
	}
	edge := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0"
	if m := uaMetadata(edge); m == nil || m.Platform != "Windows" || m.Brands[2].Brand != "Microsoft Edge" {
		t.Fatalf("edge: %+v", m)
	}
	if uaMetadata("Mozilla/5.0 (X11; Linux x86_64; rv:120.0) Gecko/20100101 Firefox/120.0") != nil {
		t.Fatal("firefox deveria dar nil")
	}
}
