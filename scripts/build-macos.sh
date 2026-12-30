#!/bin/bash
# Build the local app from source on Apple Silicon. Network access is needed only for Go dependencies and the two pinned models.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ "$(uname -s)" == Darwin && "$(uname -m)" == arm64 ]] || { echo "Apple Silicon macOS required."; exit 1; }
for tool in go cargo cc curl /usr/bin/codesign /usr/bin/shasum /usr/bin/iconutil /usr/bin/sips; do
  command -v "$tool" >/dev/null || { echo "Missing tool: $tool"; exit 1; }
done
APP="$PWD/build/TinyASR Local.app"
[[ ! -e "$APP" ]] || { echo "Move the existing build/TinyASR Local.app before rebuilding."; exit 1; }
BUILD="$PWD/build"
mkdir -p "$BUILD/models"
REV=c2e03f26442ab2e4b9e14c3919a85eede2f86d84
download_model() {
  local name="$1" digest="$2" out="$BUILD/models/$1.gz"
  if [[ ! -f "$out" ]]; then
    curl -fL --retry 2 "https://raw.githubusercontent.com/dkaraush/tinyasr/$REV/models/$name.gz" -o "$out.part"
    mv "$out.part" "$out"
  fi
  printf '%s  %s\n' "$digest" "$out" | /usr/bin/shasum -a 256 -c -
  gzip -dc "$out" > "$BUILD/models/$name"
}
download_model en-ru-uk.tzf 5215d4e6c90b9c119f1267862d83833ba5b6ea9c28c5df4ebefe4265e26f2f53
download_model silero_vad.onnx 4f4fd094f7d05a852d037c5c190c91fd2c0b87047f4f788da63ad7322e7fbc13
export MACOSX_DEPLOYMENT_TARGET=13.0
CARGO_TARGET_DIR="$BUILD/rust" cargo build --manifest-path third_party/tinyasr/Cargo.toml --release --locked --offline --features c-api
cc -O2 -Ithird_party/tinyasr/include engine/tasr.c "$BUILD/rust/release/libtinyasr.a" -o "$BUILD/tasr-bin"
GOTOOLCHAIN=local go mod download
GOTOOLCHAIN=local go mod verify
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -buildvcs=false -tags=mygo_nodownload,mygo_noinspector -o "$BUILD/TinyASR Local" .
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources/models"
cp "$BUILD/TinyASR Local" "$APP/Contents/MacOS/TinyASR Local"
cp "$BUILD/tasr-bin" "$APP/Contents/Resources/"
cp "$BUILD/models/en-ru-uk.tzf" "$BUILD/models/silero_vad.onnx" "$APP/Contents/Resources/models/"
cp packaging/Info.plist "$APP/Contents/Info.plist"
cp LICENSE THIRD_PARTY_LICENSES NOTICE.md "$APP/Contents/Resources/"
mkdir -p "$BUILD/AppIcon.iconset"
for n in 16 32 128 256 512; do
 /usr/bin/sips -z "$n" "$n" icon.png --out "$BUILD/AppIcon.iconset/icon_${n}x${n}.png" >/dev/null
 m=$((n*2))
 /usr/bin/sips -z "$m" "$m" icon.png --out "$BUILD/AppIcon.iconset/icon_${n}x${n}@2x.png" >/dev/null
done
/usr/bin/iconutil -c icns "$BUILD/AppIcon.iconset" -o "$APP/Contents/Resources/AppIcon.icns"
/usr/bin/codesign --force --sign - --timestamp=none "$APP/Contents/Resources/tasr-bin"
/usr/bin/codesign --force --sign - --timestamp=none "$APP"
/usr/bin/codesign --verify --deep --strict --verbose=2 "$APP"
printf '\nBuilt: %s\nOpen it from Finder. Grant microphone and Accessibility only if you trust this local build.\n' "$APP"
