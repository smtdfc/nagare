
#!/usr/bin/env bash
set -euo pipefail

CWD="$(pwd)"
DIST="$CWD/dist"
REPO="nagare-agent/nagare"
ASSET="nagare-linux-amd64.tar.gz"

BIN="$HOME/.local/bin"
APPS="$HOME/.local/share/nagare"
APPDIR="$HOME/.local/share/applications"
ICON_DIR="$HOME/.local/share/icons/hicolor/scalable/apps"

install_local() {
    local dist="$1"

    echo "Installing Nagare"

    mkdir -p "$BIN" "$APPS" "$APPDIR" "$ICON_DIR"

    install -m 755 "$dist/nagare-core" "$BIN/nagare-core"
    install -m 755 "$dist/nagare" "$BIN/nagare"

    if [ -f "$dist/resources/icon.svg" ]; then
        install -m 644 \
            "$dist/resources/icon.svg" \
            "$ICON_DIR/nagare-icon.svg"
    fi

    if [ -f "$dist/nagare-desktop.AppImage" ]; then
        install -m 755 \
            "$dist/nagare-desktop.AppImage" \
            "$APPS/nagare-desktop.AppImage"

        ln -sf "$APPS/nagare-desktop.AppImage" \
            "$BIN/nagare-desktop"

        cat > "$APPDIR/nagare.desktop" <<EOF
[Desktop Entry]
Name=Nagare
Exec=$BIN/nagare-desktop
TryExec=$BIN/nagare-desktop
Version=1.0
Comment=Nagare Desktop Application
Icon=nagare-icon
Terminal=false
Type=Application
Categories=Development;
StartupNotify=true
EOF
        chmod 644 "$APPDIR/nagare.desktop"

        local desktop_dir
        desktop_dir="$(xdg-user-dir DESKTOP 2>/dev/null || echo "$HOME/Desktop")"
        if [ -d "$desktop_dir" ]; then
            install -m 755 "$APPDIR/nagare.desktop" "$desktop_dir/nagare.desktop"
            gio set "$desktop_dir/nagare.desktop" metadata::trusted true 2>/dev/null || true
        fi
    fi

    if command -v update-desktop-database >/dev/null 2>&1; then
        update-desktop-database "$APPDIR" >/dev/null 2>&1 || true
    fi
    echo "DONE (ensure $BIN is in your PATH)"
}

install_from_github() {
    local os arch version url tmp_dir
    os="$(uname -s)"
    arch="$(uname -m)"
    if [ "$os" != "Linux" ] || [ "$arch" != "x86_64" ]; then
        echo "Unsupported platform: $os/$arch (supported: Linux/x86_64)" >&2
        exit 1
    fi

    for cmd in curl tar; do
        if ! command -v "$cmd" >/dev/null 2>&1; then
            echo "Missing required command: $cmd" >&2
            exit 1
        fi
    done

    version="${NAGARE_VERSION:-latest}"
    if [ "$version" = "latest" ]; then
        url="https://github.com/$REPO/releases/latest/download/$ASSET"
    else
        url="https://github.com/$REPO/releases/download/$version/$ASSET"
    fi

    tmp_dir="$(mktemp -d)"
    trap 'rm -rf "$tmp_dir"' EXIT

    echo "Downloading $url ..."
    curl -fsSL "$url" -o "$tmp_dir/$ASSET"
    tar -xzf "$tmp_dir/$ASSET" -C "$tmp_dir"
    install_local "$tmp_dir"
}

if [ -d "$DIST" ] && [ -f "$DIST/nagare-core" ] && [ -f "$DIST/nagare" ]; then
    install_local "$DIST"
    exit 0
fi

install_from_github
