#!/usr/bin/env bash
# Empacota o Meu Mangá para o sistema atual, em dist/:
#   Windows → MeuManga-<versão>-windows-x64-setup.exe (instalador com assistente, Inno Setup)
#             + MeuManga-<versão>-windows-x64-portatil.zip (o .exe solto, sem instalar)
#   macOS   → MeuManga-<versão>-macos.dmg         (Meu Mangá.app universal arm64+intel)
#   Linux   → MeuManga-<versão>-linux-x86_64.AppImage + .tar.gz do binário
#
# Pré-requisito: a UI já compilada e copiada para o embed (make ui).
# Uso: VERSION=0.2.0 bash scripts/package.sh   (ou `make package`)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BACKEND="$ROOT/app/backend"
ASSETS="$BACKEND/assets"
OUT="$ROOT/dist"
VERSION="${VERSION:-$(cat "$ROOT/VERSION" 2>/dev/null || echo dev)}"
VERSION="${VERSION#v}"
LDFLAGS="-s -w -X main.version=$VERSION"
APP_NAME="Meu Mangá"

if [ ! -f "$BACKEND/internal/infra/webui/dist/index.html" ]; then
	echo "✗ UI não compilada — rode 'make ui' antes" >&2
	exit 1
fi

mkdir -p "$OUT"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

case "$(uname -s)" in
	Darwin) TARGET=macos ;;
	Linux) TARGET=linux ;;
	MINGW* | MSYS* | CYGWIN*) TARGET=windows ;;
	*) echo "✗ sistema não suportado: $(uname -s)" >&2; exit 1 ;;
esac

package_windows() {
	echo "→ Windows: gerando recursos (ícone + versão)…"
	local ver4="${VERSION%%-*}.0"
	(cd "$BACKEND/cmd/meumanga" && go run github.com/tc-hib/go-winres@v0.3.3 simply \
		--icon "$ASSETS/icon.ico" --manifest gui \
		--product-name "$APP_NAME" --file-description "$APP_NAME" \
		--product-version "$ver4" --file-version "$ver4" \
		--original-filename MeuManga.exe --copyright "pedrorcruzz")
	echo "→ Windows: compilando MeuManga.exe…"
	(cd "$BACKEND" && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
		go build -trimpath -ldflags "$LDFLAGS -H windowsgui" -o "$WORK/MeuManga.exe" ./cmd/meumanga)
	rm -f "$BACKEND"/cmd/meumanga/*.syso

	echo "→ Windows: imagens do assistente…"
	(cd "$BACKEND" && go run ./cmd/wizardart "$WORK/wizard")

	echo "→ Windows: compilando o instalador (Inno Setup)…"
	local iscc="${ISCC:-}"
	if [ -z "$iscc" ]; then
		for c in "/c/Program Files (x86)/Inno Setup 6/ISCC.exe" "/c/Program Files/Inno Setup 6/ISCC.exe"; do
			[ -x "$c" ] && iscc="$c" && break
		done
	fi
	if [ -z "$iscc" ] && command -v iscc >/dev/null 2>&1; then iscc=iscc; fi
	if [ -z "$iscc" ]; then
		echo "→ Windows: instalando o Inno Setup…"
		choco install innosetup -y --no-progress >/dev/null
		iscc="/c/Program Files (x86)/Inno Setup 6/ISCC.exe"
	fi
	# MSYS2_ARG_CONV_EXCL: o Git Bash não pode transformar /D… e /O… em caminhos
	MSYS2_ARG_CONV_EXCL='*' "$iscc" /Q "/DAppVersion=$VERSION" "/DAppNumVersion=${VERSION%%-*}" "/DRootDir=$(cygpath -w "$ROOT")" \
		"/DBinaryPath=$(cygpath -w "$WORK/MeuManga.exe")" "/DArtDir=$(cygpath -w "$WORK/wizard")" \
		"/O$(cygpath -w "$OUT")" "$(cygpath -w "$ROOT/installer/windows/setup.iss")"
	local setup="$OUT/MeuManga-$VERSION-windows-x64-setup.exe"
	[ -f "$setup" ] || { echo "✗ instalador não gerado" >&2; exit 1; }
	echo "✓ $setup"

	# versão portátil: o mesmo .exe num .zip, para quem não quer instalar
	local zip="$OUT/MeuManga-$VERSION-windows-x64-portatil.zip"
	rm -f "$zip"
	if command -v zip >/dev/null 2>&1; then
		(cd "$WORK" && zip -q "$zip" MeuManga.exe)
	else
		powershell -NoProfile -Command "Compress-Archive -Path '$(cygpath -w "$WORK/MeuManga.exe")' -DestinationPath '$(cygpath -w "$zip")'"
	fi
	echo "✓ $zip"
}

package_macos() {
	local app="$WORK/$APP_NAME.app"
	mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
	for arch in arm64 amd64; do
		echo "→ macOS: compilando ${arch}…"
		(cd "$BACKEND" && CGO_ENABLED=1 GOOS=darwin GOARCH=$arch \
			go build -trimpath -ldflags "$LDFLAGS" -o "$WORK/meumanga-$arch" ./cmd/meumanga)
	done
	lipo -create -output "$app/Contents/MacOS/meumanga" "$WORK/meumanga-arm64" "$WORK/meumanga-amd64"
	cp "$ASSETS/icon.icns" "$app/Contents/Resources/icon.icns"
	cat > "$app/Contents/Info.plist" <<-PLIST
	<?xml version="1.0" encoding="UTF-8"?>
	<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
	<plist version="1.0">
	<dict>
		<key>CFBundleName</key><string>$APP_NAME</string>
		<key>CFBundleDisplayName</key><string>$APP_NAME</string>
		<key>CFBundleIdentifier</key><string>io.github.pedrorcruzz.meumanga</string>
		<key>CFBundleExecutable</key><string>meumanga</string>
		<key>CFBundleIconFile</key><string>icon</string>
		<key>CFBundlePackageType</key><string>APPL</string>
		<key>CFBundleShortVersionString</key><string>${VERSION%%-*}</string>
		<key>CFBundleVersion</key><string>$VERSION</string>
		<key>LSMinimumSystemVersion</key><string>11.0</string>
		<key>LSUIElement</key><true/>
		<key>NSHighResolutionCapable</key><true/>
	</dict>
	</plist>
	PLIST
	# assinatura ad-hoc (sem conta de desenvolvedor): o macOS exige no Apple Silicon
	codesign --force --deep --sign - "$app"

	echo "→ macOS: gerando .dmg…"
	local stage="$WORK/dmg"
	mkdir -p "$stage"
	cp -R "$app" "$stage/"
	ln -s /Applications "$stage/Applications"
	local dmg="$OUT/MeuManga-$VERSION-macos.dmg"
	rm -f "$dmg"
	hdiutil create -quiet -volname "$APP_NAME" -srcfolder "$stage" -ov -format UDZO "$dmg"
	echo "✓ $dmg"
}

package_linux() {
	echo "→ Linux: compilando…"
	(cd "$BACKEND" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build -trimpath -ldflags "$LDFLAGS" -o "$WORK/meumanga" ./cmd/meumanga)

	local tgz="$OUT/MeuManga-$VERSION-linux-x86_64.tar.gz"
	mkdir -p "$WORK/tar/meumanga"
	cp "$WORK/meumanga" "$ASSETS/icon.png" "$WORK/tar/meumanga/"
	cp "$ROOT/scripts/linux/meumanga.desktop" "$WORK/tar/meumanga/"
	tar -C "$WORK/tar" -czf "$tgz" meumanga
	echo "✓ $tgz"

	echo "→ Linux: gerando AppImage…"
	local appdir="$WORK/AppDir"
	mkdir -p "$appdir/usr/bin"
	cp "$WORK/meumanga" "$appdir/usr/bin/meumanga"
	cp "$ASSETS/icon.png" "$appdir/meumanga.png"
	cp "$ROOT/scripts/linux/meumanga.desktop" "$appdir/meumanga.desktop"
	cat > "$appdir/AppRun" <<-'APPRUN'
	#!/bin/sh
	HERE="$(dirname "$(readlink -f "$0")")"
	exec "$HERE/usr/bin/meumanga" "$@"
	APPRUN
	chmod +x "$appdir/AppRun"

	local tool="${APPIMAGETOOL:-$WORK/appimagetool}"
	if [ ! -x "$tool" ]; then
		curl -fsSL -o "$tool" \
			https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage
		chmod +x "$tool"
	fi
	local img="$OUT/MeuManga-$VERSION-linux-x86_64.AppImage"
	ARCH=x86_64 "$tool" --appimage-extract-and-run --no-appstream "$appdir" "$img" >/dev/null
	echo "✓ $img"
}

"package_$TARGET"
