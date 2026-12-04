#!/bin/sh
# Builds dist/podpilot_<version>_amd64.deb from build/bin/podpilot. Usage: build/linux/deb.sh [version]
set -e
here=$(cd "$(dirname "$0")/../.." && pwd)
ver=${1:-0.1.0}
root=$(mktemp -d)
install -Dm755 "$here/build/bin/podpilot" "$root/usr/bin/podpilot"
install -Dm644 "$here/build/appicon.png" "$root/usr/share/icons/hicolor/512x512/apps/podpilot.png"
mkdir -p "$root/usr/share/applications" "$root/DEBIAN"
cat > "$root/usr/share/applications/podpilot.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=PodPilot
Comment=Kubernetes multi-cluster manager
Exec=podpilot %u
MimeType=x-scheme-handler/podpilot;
Icon=podpilot
Terminal=false
Categories=Development;System;
StartupWMClass=podpilot
EOF
cat > "$root/DEBIAN/control" <<EOF
Package: podpilot
Version: $ver
Architecture: amd64
Maintainer: Antonio Bifulco
Depends: libgtk-3-0, libwebkit2gtk-4.1-0
Section: devel
Priority: optional
Homepage: https://github.com/3f3st0228k/podpilot
Description: Kubernetes multi-cluster manager
 Desktop app to browse, edit and debug Kubernetes clusters.
EOF
mkdir -p "$here/dist"
dpkg-deb --root-owner-group --build "$root" "$here/dist/podpilot_${ver}_amd64.deb"
rm -rf "$root"
