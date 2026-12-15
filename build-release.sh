#!/usr/bin/env bash
set -euo pipefail
umask 077

cd "$(dirname "$0")"

VERSION=$(sed -n 's/^version=//p' module.prop)
ROOT="$PWD"
STAGE="$ROOT/build/release-$VERSION"
DIST="$ROOT/dist"
NAME="APatch-Native-$VERSION-arm64.zip"

test -n "$VERSION"
test "$(uname -m)" = aarch64

mkdir -p "$STAGE/bin" "$STAGE/scripts"
mkdir -p "$STAGE/config" "$DIST"

echo "=== Building APatch Native $VERSION ==="

for name in apn apn-netd apn-portd apn-portctl; do
    echo "Building $name"

    GO111MODULE=off go build \
        -trimpath \
        -ldflags="-s -w" \
        -o "$STAGE/bin/$name" \
        "./cmd/$name"

    chmod 700 "$STAGE/bin/$name"
done

echo "=== Preparing module files ==="

cp module.prop customize.sh service.sh \
    uninstall.sh skip_mount "$STAGE/"

for name in config identity launch network ports \
    start-native storage supervisor veth; do
    cp "scripts/$name.sh" "$STAGE/scripts/"
done

for name in native devices ports storage; do
    cp "config/$name.conf" "$STAGE/config/"
done

chmod 700 "$STAGE/"*.sh
chmod 700 "$STAGE/scripts/"*.sh
chmod 600 "$STAGE/config/"*.conf
chmod 644 "$STAGE/module.prop" "$STAGE/skip_mount"

echo "=== Binary verification ==="

file "$STAGE/bin/"*
"$STAGE/bin/apn" version

echo "=== Creating module ZIP ==="

python3 - "$STAGE" "$DIST/$NAME" <<'PY'
import sys
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED

stage = Path(sys.argv[1])
output = Path(sys.argv[2])

files = [
    "module.prop",
    "customize.sh",
    "service.sh",
    "uninstall.sh",
    "skip_mount",
]

files += [
    f"bin/{name}"
    for name in ("apn", "apn-netd", "apn-portd", "apn-portctl")
]

files += [
    f"scripts/{name}.sh"
    for name in (
        "config", "identity", "launch", "network", "ports",
        "start-native", "storage", "supervisor", "veth"
    )
]

files += [
    f"config/{name}.conf"
    for name in ("native", "devices", "ports", "storage")
]

with ZipFile(output, "w", ZIP_DEFLATED, compresslevel=9) as z:
    for name in sorted(files):
        z.write(stage / name, name)

with ZipFile(output) as z:
    assert z.testzip() is None
    assert sorted(z.namelist()) == sorted(files)
    z.printdir()

print(f"\nArchive verified: {output}")
PY

cd "$DIST"

sha256sum "$NAME" > "$NAME.sha256"
sha256sum -c "$NAME.sha256"

ls -lh "$NAME" "$NAME.sha256"

echo APN_RELEASE_ZIP_COMPLETE
