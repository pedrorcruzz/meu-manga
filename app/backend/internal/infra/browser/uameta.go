package browser

import (
	"regexp"
	"strings"

	"github.com/go-rod/rod/lib/proto"
)

var chromeVerRe = regexp.MustCompile(`Chrome/(\d+)\.`)

// uaMetadata monta as client hints (navigator.userAgentData / Sec-CH-UA)
// coerentes com o UA. Devolve nil se o UA não for de Chrome/Chromium.
func uaMetadata(ua string) *proto.EmulationUserAgentMetadata {
	m := chromeVerRe.FindStringSubmatch(ua)
	if m == nil {
		return nil
	}
	major := m[1]
	brand := "Google Chrome"
	if strings.Contains(ua, "Edg/") {
		brand = "Microsoft Edge"
	}
	platform, arch, bitness := "Linux", "x86", "64"
	switch {
	case strings.Contains(ua, "Windows"):
		platform = "Windows"
	case strings.Contains(ua, "Macintosh"):
		platform = "macOS"
		arch = "arm"
	case strings.Contains(ua, "Android"):
		platform = "Android"
		arch = ""
	}
	return &proto.EmulationUserAgentMetadata{
		Brands: []*proto.EmulationUserAgentBrandVersion{
			{Brand: "Not;A=Brand", Version: "24"},
			{Brand: "Chromium", Version: major},
			{Brand: brand, Version: major},
		},
		FullVersion:  major + ".0.0.0",
		Platform:     platform,
		Architecture: arch,
		Bitness:      bitness,
		Mobile:       strings.Contains(ua, "Mobile"),
	}
}
