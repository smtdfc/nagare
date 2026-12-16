CWD=$(pwd)
DIST="$CWD/dist"

mkdir -p "$DIST" "$DIST"/resources

echo "Copying resource ..."
cp "$CWD"/resources/* \
   "$DIST/resources"

echo "Generating Typescript code"
sh "$CWD/scripts/gen-ts.sh"

echo "Building core"
cd "$CWD/internal"
dix wire
go build -o "$DIST/nagare-core" ./main.go 
cd -

echo "Building cli"
go build -o "$DIST/nagare" "$CWD/cli/main.go"

echo "Building desktop app"
cd "$CWD/client/desktop"
pnpm tauri build
cp "$CWD"/target/release/bundle/appimage/*.AppImage \
   "$DIST/nagare-desktop.AppImage"
cd -


