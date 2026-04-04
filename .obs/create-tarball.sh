#!/usr/bin/env bash
# Create source tarballs for OBS/packaging
# Usage: ./create-tarball.sh [version]
set -euo pipefail
export COPYFILE_DISABLE=1

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

if [ -n "${1:-}" ]; then
    VERSION="$1"
else
    VERSION=$(git describe --tags --abbrev=0 2>/dev/null || echo "0.1.0")
    VERSION="${VERSION#v}"
fi

PACKAGE_NAME="apache-waf-ui"
PKG_DIR="${PACKAGE_NAME}-${VERSION}"
ORIG_TARBALL="${PACKAGE_NAME}_${VERSION}.orig.tar.gz"
DEBIAN_TARBALL="${PACKAGE_NAME}_${VERSION}-1.debian.tar.xz"
FULL_TARBALL="${PACKAGE_NAME}-${VERSION}.tar.gz"
OUTPUT_DIR="$SCRIPT_DIR/$VERSION"

echo "==> Creating tarballs for ${PACKAGE_NAME} version ${VERSION}"
rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"

TEMP_DIR=$(mktemp -d)
trap "rm -rf $TEMP_DIR" EXIT
WORK_DIR="$TEMP_DIR/$PKG_DIR"
mkdir -p "$WORK_DIR"

echo "==> Exporting source tree..."
git archive --format=tar HEAD | tar -x -C "$WORK_DIR"

# Vendor Go dependencies for offline OBS build
echo "==> Vendoring Go dependencies..."
(cd "$WORK_DIR" && go mod vendor 2>/dev/null || true)

echo "==> Creating orig tarball: $ORIG_TARBALL"
(cd "$TEMP_DIR" && tar --format=ustar -czf "$OUTPUT_DIR/$ORIG_TARBALL" \
    --exclude="$PKG_DIR/debian" --exclude="$PKG_DIR/.github" \
    --exclude="$PKG_DIR/.obs" --exclude="$PKG_DIR/.ai" \
    --exclude="$PKG_DIR/.git*" --exclude="$PKG_DIR/.editorconfig" \
    --exclude="$PKG_DIR/.DS_Store" --exclude="._*" \
    "$PKG_DIR")

echo "==> Creating full tarball: $FULL_TARBALL"
(cd "$TEMP_DIR" && tar --format=ustar -czf "$OUTPUT_DIR/$FULL_TARBALL" \
    --exclude="$PKG_DIR/.github" --exclude="$PKG_DIR/.obs" \
    --exclude="$PKG_DIR/.ai" --exclude="$PKG_DIR/.git*" \
    --exclude="$PKG_DIR/.editorconfig" --exclude="$PKG_DIR/.DS_Store" \
    --exclude="._*" "$PKG_DIR")

echo "==> Creating debian tarball: $DEBIAN_TARBALL"
DEBIAN_DIR="$TEMP_DIR/debian"
rm -rf "$DEBIAN_DIR"
mkdir -p "$DEBIAN_DIR/source"
cp "$SCRIPT_DIR/debian.changelog" "$DEBIAN_DIR/changelog"
cp "$SCRIPT_DIR/debian.control" "$DEBIAN_DIR/control"
cp "$SCRIPT_DIR/debian.rules" "$DEBIAN_DIR/rules"
chmod +x "$DEBIAN_DIR/rules"
echo "10" > "$DEBIAN_DIR/compat"
echo "3.0 (quilt)" > "$DEBIAN_DIR/source/format"

cat > "$DEBIAN_DIR/copyright" << 'COPYRIGHT_EOF'
Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/
Upstream-Name: apache-waf-ui
Upstream-Contact: Rumen Damyanov <contact@rumenx.com>
Source: https://github.com/RumenDamyanov/apache-waf-ui

Files: *
Copyright: 2026 Rumen Damyanov
License: Apache-2.0

License: Apache-2.0
 Licensed under the Apache License, Version 2.0 (the "License");
 you may not use this file except in compliance with the License.
 You may obtain a copy of the License at
 .
     https://www.apache.org/licenses/LICENSE-2.0
 .
 Unless required by applicable law or agreed to in writing, software
 distributed under the License is distributed on an "AS IS" BASIS,
 WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 See the License for the specific language governing permissions and
 limitations under the License.
COPYRIGHT_EOF

tar --format=ustar --exclude='._*' --exclude='.DS_Store' -cJf "$OUTPUT_DIR/$DEBIAN_TARBALL" -C "$TEMP_DIR" debian

echo "==> Generating .dsc file..."
DSC_FILE="$OUTPUT_DIR/${PACKAGE_NAME}_${VERSION}-1.dsc"
ORIG_SIZE=$(stat -f%z "$OUTPUT_DIR/$ORIG_TARBALL" 2>/dev/null || stat -c%s "$OUTPUT_DIR/$ORIG_TARBALL")
ORIG_MD5=$(md5sum "$OUTPUT_DIR/$ORIG_TARBALL" 2>/dev/null | awk '{print $1}' || md5 -q "$OUTPUT_DIR/$ORIG_TARBALL")
ORIG_SHA1=$(shasum -a 1 "$OUTPUT_DIR/$ORIG_TARBALL" | awk '{print $1}')
ORIG_SHA256=$(shasum -a 256 "$OUTPUT_DIR/$ORIG_TARBALL" | awk '{print $1}')
DEB_SIZE=$(stat -f%z "$OUTPUT_DIR/$DEBIAN_TARBALL" 2>/dev/null || stat -c%s "$OUTPUT_DIR/$DEBIAN_TARBALL")
DEB_MD5=$(md5sum "$OUTPUT_DIR/$DEBIAN_TARBALL" 2>/dev/null | awk '{print $1}' || md5 -q "$OUTPUT_DIR/$DEBIAN_TARBALL")
DEB_SHA1=$(shasum -a 1 "$OUTPUT_DIR/$DEBIAN_TARBALL" | awk '{print $1}')
DEB_SHA256=$(shasum -a 256 "$OUTPUT_DIR/$DEBIAN_TARBALL" | awk '{print $1}')

GO_VER="1.22"

cat > "$DSC_FILE" <<EOF
Format: 3.0 (quilt)
Source: ${PACKAGE_NAME}
Binary: ${PACKAGE_NAME}
Architecture: any
Version: ${VERSION}-1
DEBTRANSFORM-TAR: ${PACKAGE_NAME}_${VERSION}.orig.tar.gz
Maintainer: Rumen Damyanov <contact@rumenx.com>
Homepage: https://github.com/RumenDamyanov/${PACKAGE_NAME}
Standards-Version: 4.6.0
Build-Depends: debhelper-compat (= 13), golang-go (>= 2:${GO_VER}~)
Package-List:
 ${PACKAGE_NAME} deb web optional arch=any
Checksums-Sha1:
 ${ORIG_SHA1} ${ORIG_SIZE} ${PACKAGE_NAME}_${VERSION}.orig.tar.gz
 ${DEB_SHA1} ${DEB_SIZE} ${PACKAGE_NAME}_${VERSION}-1.debian.tar.xz
Checksums-Sha256:
 ${ORIG_SHA256} ${ORIG_SIZE} ${PACKAGE_NAME}_${VERSION}.orig.tar.gz
 ${DEB_SHA256} ${DEB_SIZE} ${PACKAGE_NAME}_${VERSION}-1.debian.tar.xz
EOF

cp "$SCRIPT_DIR/${PACKAGE_NAME}.spec" "$OUTPUT_DIR/"
cp "$SCRIPT_DIR/debian.changelog" "$OUTPUT_DIR/"
cp "$SCRIPT_DIR/debian.control" "$OUTPUT_DIR/"
cp "$SCRIPT_DIR/debian.rules" "$OUTPUT_DIR/"

echo ""
echo "==> Successfully created in $OUTPUT_DIR/:"
ls -lh "$OUTPUT_DIR/"
echo ""
echo "==> Ready for OBS upload"
