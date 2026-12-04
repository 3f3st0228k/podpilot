#!/bin/sh
# Installs PodPilot for the current user: binary, icon and launcher entry (so the app shows its own icon).
set -e
here=$(cd "$(dirname "$0")/../.." && pwd)
bin="$here/build/bin/podpilot"
[ -x "$bin" ] || { echo "build first: wails build -tags webkit2_41" >&2; exit 1; }
mkdir -p ~/.local/bin ~/.local/share/applications ~/.local/share/icons/hicolor/512x512/apps
install -m755 "$bin" ~/.local/bin/podpilot
install -m644 "$here/build/appicon.png" ~/.local/share/icons/hicolor/512x512/apps/podpilot.png
cat > ~/.local/share/applications/podpilot.desktop <<EOF
[Desktop Entry]
Type=Application
Name=PodPilot
Comment=Kubernetes multi-cluster manager
Exec=$HOME/.local/bin/podpilot %u
MimeType=x-scheme-handler/podpilot;
Icon=podpilot
Terminal=false
Categories=Development;System;
StartupWMClass=podpilot
EOF
update-desktop-database ~/.local/share/applications 2>/dev/null || true
gtk-update-icon-cache -q ~/.local/share/icons/hicolor 2>/dev/null || true
echo "installed: ~/.local/bin/podpilot"
