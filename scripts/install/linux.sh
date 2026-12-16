
CWD="$(pwd)"
DIST="$CWD/dist"

BIN="$HOME/.local/bin"
APPS="$HOME/.local/share/nagare"
APPDIR="$HOME/.local/share/applications"
ICON_DIR="$HOME/.local/share/icons/hicolor/scalable/apps"

install_local() {
    local dist="$1"

    echo "Installing Nagare (local)"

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
    fi

    chmod 644 "$APPDIR/nagare.desktop"

    local desktop_dir
    desktop_dir="$(xdg-user-dir DESKTOP 2>/dev/null || echo "$HOME/Desktop")"
    if [ -d "$desktop_dir" ]; then
        install -m 755 "$APPDIR/nagare.desktop" "$desktop_dir/nagare.desktop"
        gio set "$desktop_dir/nagare.desktop" metadata::trusted true 2>/dev/null || true
    fi

    update-desktop-database "$APPDIR"
    echo "DONE"
}

if [ -d "$DIST" ]; then
    install_local "$DIST"
    exit 0
fi
