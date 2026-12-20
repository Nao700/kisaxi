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
| [hessu/aprs-symbols](https://github.com/hessu/aprs-symbols) (`sym/*.png`) | Mixed, per symbol (see below) | Not covered by KISAXI's MIT license. See `sym/README.md`. |
| [aprs-deviceid](https://github.com/aprsorg/aprs-deviceid) (`tocalls.json`) | CC BY-SA 2.0 | By Hessu OH7LZB. A converted data file. Attribution is shown in the About tab. Only this data file carries the ShareAlike condition; it does not affect the MIT license of KISAXI's source code. |

### APRS symbol images / APRS シンボル画像 (`src/web/sym/`)

`aprs-symbols-24-0.png`, `-1.png`, `-2.png` are copied unchanged from
[hessu/aprs-symbols](https://github.com/hessu/aprs-symbols) (commit `f2286a9`), the aprs.fi
symbol set assembled by Heikki Hannikainen, OH7LZB. These images are **not** covered by
KISAXI's MIT license. The set has no single license; the status of each symbol is listed in
that repository's [COPYRIGHT.md](https://github.com/hessu/aprs-symbols/blob/master/COPYRIGHT.md). In summary:

- Original designs by OH7LZB: [CC BY-SA 2.0](https://creativecommons.org/licenses/by-sa/2.0/).
- `/=` railroad engine: by Wikipedia user Richtom80, CC BY-SA 2.5 / 2.0 / 1.0.
- `/b` bicycle: by Wikipedia user Al2, [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/).
- Lighthouse: from the OpenStreetMap wiki (`File:Lighthouse.svg`), CC BY-SA 2.0.
- Several symbols are public-domain works (openclipart.org, Wikimedia Commons, MUTCD), adapted by OH7LZB.
- Many symbols are vectorized by OH7LZB after the classic APRS bitmap set (G4IDE / KH4G / WA8LMF). Upstream states their licensing as **unknown**.
- `/M` (Apple), `/Z` (Microsoft) and the Kenwood symbol are vectorized logos; those logos and trademarks belong to their owners.

アイコン画像は KISAXI の MIT ライセンスの対象外です。シンボルごとの権利は上記 COPYRIGHT.md のとおりで、
旧来の APRS シンボルを元にしたものは上流でも「権利不明」とされています。

## Map data and tiles (not bundled / 同梱せず、実行時に取得)

Map tiles are fetched from OpenStreetMap at runtime. © OpenStreetMap contributors (ODbL), subject to the [Tile Usage Policy](https://operations.osmfoundation.org/policies/tiles/).

## Not bundled: librtlsdr (GPL-2.0-or-later)

KISAXI's RTL-SDR support loads `rtlsdr.dll` / `librtlsdr.so` at runtime through purego (dlopen / LoadLibrary). No librtlsdr code is included in KISAXI's source or executables; the user supplies the library. librtlsdr is licensed under GPL-2.0-or-later by its authors and is not covered by KISAXI's MIT license.
librtlsdr は KISAXI に同梱しておらず、利用者が用意したライブラリを実行時に読み込むだけです。

## Android wrapper (`android/`)

The Android app is Kotlin code using only the Android SDK / Kotlin standard library (no extra Gradle dependencies). It packages the KISAXI Linux/arm64 executable.
