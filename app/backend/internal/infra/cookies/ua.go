package cookies

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Kind diz como o navegador monta o User-Agent a partir da versão em disco.
type Kind int

const (
	// KindChrome: "Last Version" é a versão do Chromium (Chrome, Chromium, Brave,
	// Arc, Dia…). O UA é o do Chrome com essa major.
	KindChrome Kind = iota
	// KindEdge: versão do Edge = versão do Chromium; o UA ganha " Edg/…".
	KindEdge
	// KindOpera: "Last Version" é a versão do Opera, ~15 majors atrás do Chromium.
	KindOpera
	// KindOther: a versão em disco não diz qual é o Chromium (ex.: Vivaldi). O UA
	// fica a cargo do navegador que abriu o app ou do UA padrão.
	KindOther
)

// operaChromiumOffset aproxima a major do Chromium a partir da major do Opera
// (Opera 115 → Chromium 130). Bate no Opera e no Opera GX desde 2023.
const operaChromiumOffset = 15

// platformToken é o trecho do UA que identifica o sistema, igual ao que o Chrome
// manda em cada SO (o Chrome congela essas strings desde o "UA reduction").
func platformToken(goos string) string {
	switch goos {
	case "windows":
		return "Windows NT 10.0; Win64; x64"
	case "darwin":
		return "Macintosh; Intel Mac OS X 10_15_7"
	default:
		return "X11; Linux x86_64"
	}
}

// ChromeUA monta o UA reduzido do Chrome para uma major e um SO.
func ChromeUA(goos string, major int) string {
	return "Mozilla/5.0 (" + platformToken(goos) + ") AppleWebKit/537.36 " +
		"(KHTML, like Gecko) Chrome/" + strconv.Itoa(major) + ".0.0.0 Safari/537.36"
}

// DefaultUA é o UA de reserva quando nada melhor é conhecido.
func DefaultUA(goos string) string { return ChromeUA(goos, 150) }

// majorOf devolve a major de "143.0.7499.170" (0 se não der pra ler).
func majorOf(version string) int {
	head, _, _ := strings.Cut(strings.TrimSpace(version), ".")
	n, err := strconv.Atoi(head)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// BuildUA monta o UA que o navegador `kind`, na versão em disco `version`, manda
// no SO `goos`. Vazio quando a versão não basta para saber o Chromium.
func BuildUA(goos string, kind Kind, version string) string {
	major := majorOf(version)
	if major == 0 {
		return ""
	}
	switch kind {
	case KindChrome:
		return ChromeUA(goos, major)
	case KindEdge:
		return ChromeUA(goos, major) + " Edg/" + strconv.Itoa(major) + ".0.0.0"
	case KindOpera:
		return ChromeUA(goos, major+operaChromiumOffset) + " OPR/" + strconv.Itoa(major) + ".0.0.0"
	}
	return ""
}

// readVersion lê o arquivo "Last Version" que o Chromium grava na pasta de dados
// (existe no Windows, macOS e Linux).
func readVersion(dataDir string) string {
	b, err := os.ReadFile(filepath.Join(dataDir, "Last Version"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
