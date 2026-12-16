# Third-party notices / 第三者の著作物について

KISAXI itself is released under the MIT License (see `LICENSE`).
KISAXI 本体は MIT ライセンスです（`LICENSE` を参照）。以下は、KISAXI が利用・同梱している第三者の著作物です。

## Go modules (linked into the executable / 実行ファイルに組み込み)

| Component | License | Copyright |
|---|---|---|
| [go.bug.st/serial](https://github.com/bugst/go-serial) v1.8.0 | BSD-3-Clause | Copyright (c) 2014-2023 Cristian Maglie, and contributors |
| [golang.org/x/text](https://pkg.go.dev/golang.org/x/text) | BSD-3-Clause | Copyright 2009 The Go Authors |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | BSD-3-Clause | Copyright 2009 The Go Authors |
| [github.com/ebitengine/purego](https://github.com/ebitengine/purego) v0.11.2 | Apache-2.0 | Copyright 2022 The Ebitengine Authors |

The full license texts are available in each module's repository (and in the Go module cache as `LICENSE`).
Apache-2.0 / BSD の全文は各リポジトリの `LICENSE` を参照してください。

## Bundled web assets (`src/web/`)

| Component | License | Notes |
|---|---|---|
| [Leaflet](https://leafletjs.com/) 1.9.4 (`vendor/leaflet.js`, `vendor/leaflet.css`) | BSD-2-Clause | © 2010-2023 Vladimir Agafonkin, © 2010-2011 CloudMade. The copyright header is kept in the file. |
| [hessu/aprs-symbols](https://github.com/hessu/aprs-symbols) (`sym/*.png`) | See that repository's `COPYRIGHT.md` | Per-symbol credits are listed there. Reused here as images only. |
| [aprs-deviceid](https://github.com/aprsorg/aprs-deviceid) (`tocalls.json`) | CC BY-SA 2.0 | By Hessu OH7LZB. A converted data file. Attribution is shown in the About tab. Only this data file carries the ShareAlike condition; it does not affect the MIT license of KISAXI's source code. |

## Map data and tiles (not bundled / 同梱せず、実行時に取得)

Map tiles are fetched from OpenStreetMap at runtime. © OpenStreetMap contributors (ODbL), subject to the [Tile Usage Policy](https://operations.osmfoundation.org/policies/tiles/).

## Not bundled: librtlsdr (GPL-2.0-or-later)

KISAXI's RTL-SDR support loads `rtlsdr.dll` / `librtlsdr.so` at runtime through purego (dlopen / LoadLibrary). No librtlsdr code is included in KISAXI's source or executables; the user supplies the library. librtlsdr is licensed under GPL-2.0-or-later by its authors and is not covered by KISAXI's MIT license.
librtlsdr は KISAXI に同梱しておらず、利用者が用意したライブラリを実行時に読み込むだけです。

## Android wrapper (`android/`)

The Android app is Kotlin code using only the Android SDK / Kotlin standard library (no extra Gradle dependencies). It packages the KISAXI Linux/arm64 executable.
