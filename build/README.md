# Build Directory

The build directory houses build files and assets for the macOS app bundle.

Structure:

* `bin` - Output directory
* `darwin` - macOS specific files
* `config.yml` - Wails project configuration: app identity (`info`) and dev mode tasks
* `appicon.svg` - Source icon (macOS squircle, 1024x1024 canvas)
* `appicon.png` - Rasterized icon consumed by `wails3 generate icons`

## macOS

The `darwin` directory holds files specific to Mac builds.

- `Info.plist` - main plist used when packaging the app bundle.
- `Info.dev.plist` - same as the main plist with the dev bundle identifier, used by debug builds.
- `icons.icns` - generated from `appicon.png` during builds (not tracked).

Only arm64 macOS is supported; `scripts/bundle.sh` enforces this and produces the publishable
artifacts under `dist/`.

The icon source can be regenerated after editing `appicon.svg` (Quick Look renders the SVG with
alpha and filters intact):

```sh
qlmanage -t -s 1024 -o build build/appicon.svg
mv build/appicon.svg.png build/appicon.png
```

`wails3 generate icons` converts `appicon.png` into `build/darwin/icons.icns` on the next build.
