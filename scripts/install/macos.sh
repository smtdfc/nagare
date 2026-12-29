#!/usr/bin/env bash
set -euo pipefail

CWD="$(pwd)"
DIST="$CWD/dist"
REPO="nagare-agent/nagare"
ASSET="nagare-darwin-amd64.tar.gz"

BIN="$HOME/.local/bin"
APPS="$HOME/Applications"
SHARE="$HOME/.local/share/nagare"

strip_quarantine() {
    if command -v xattr >/dev/null 2>&1; then
        xattr -dr com.apple.quarantine "$1" 2>/dev/null || true
    fi
}

install_local() {
    local dist="$1"

    echo "Installing Nagare"

    mkdir -p "$BIN" "$SHARE"

    install -m 755 "$dist/nagare-core" "$BIN/nagare-core"
    install -m 755 "$dist/nagare" "$BIN/nagare"
    strip_quarantine "$BIN/nagare-core"
    strip_quarantine "$BIN/nagare"

    if [ -f "$dist/resources/icon.svg" ]; then
        install -m 644 \
            "$dist/resources/icon.svg" \
            "$SHARE/nagare-icon.svg"
    fi

    local app_bundle=""
    for candidate in \
        "$dist/Nagare.app" \
        "$dist/nagare-desktop.app" \
        "$dist/nagare-desktop-app.app"
    do
        if [ -d "$candidate" ]; then
            app_bundle="$candidate"
            break
        fi
    done

    if [ -n "$app_bundle" ]; then
        mkdir -p "$APPS"
        rm -rf "$APPS/Nagare.app"
        cp -R "$app_bundle" "$APPS/Nagare.app"
        strip_quarantine "$APPS/Nagare.app"

        cat > "$BIN/nagare-desktop" <<EOF
#!/usr/bin/env bash
exec open -a "$APPS/Nagare.app" "\$@"
EOF
        chmod 755 "$BIN/nagare-desktop"
    elif [ -f "$dist/nagare-desktop" ]; then
        install -m 755 "$dist/nagare-desktop" "$BIN/nagare-desktop"
        strip_quarantine "$BIN/nagare-desktop"
    elif [ -f "$dist/nagare-desktop-app" ]; then
        install -m 755 "$dist/nagare-desktop-app" "$BIN/nagare-desktop"
        strip_quarantine "$BIN/nagare-desktop"
    fi

    echo "DONE (ensure $BIN is in your PATH)"
    case ":$PATH:" in
        *":$BIN:"*) ;;
        *)
            echo "Hint: add the following to your shell profile (~/.zshrc or ~/.bash_profile):"
            echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
            ;;
    esac
}

install_from_github() {
    local os arch version url tmp_dir
    os="$(uname -s)"
    arch="$(uname -m)"
    if [ "$os" != "Darwin" ]; then
        echo "Unsupported OS: $os (this script is for macOS)" >&2
        exit 1
    fi

    case "$arch" in
        x86_64) ;;
        arm64)
            echo "Note: Apple Silicon detected; downloading $ASSET (requires Rosetta 2)."
            ;;
        *)
            echo "Unsupported architecture: $arch (supported: x86_64, arm64 via Rosetta 2)" >&2
            exit 1
            ;;
    esac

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
