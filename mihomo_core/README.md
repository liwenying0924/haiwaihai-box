# Haiwaihai.box Mihomo adapter

This directory builds `libhaiwaihai.so`, the optional second proxy engine used
by Haiwaihai.box on HarmonyOS.

## Licensing and provenance

- `core.go`, `napi.go`, `protect.go`, and `stub_host.go` are original
  Haiwaihai.box code licensed GPL-3.0-or-later. They were rewritten on
  2026-12-27; earlier prototype adapter files from hwClash are not part of this
  source tree.
- `third_party/mihomo` is a vendored OpenHarmony adaptation of MetaCubeX
  Mihomo. Its upstream `LICENSE` (GPL-3.0) is retained at its root. The
  snapshot came from https://github.com/kywky/hwClash (repository updated
  2026-10-26). The snapshot's README states an intention to use GPL-3.0; its
  repository has no standalone license file. Keep this attribution when
  redistributing and do not remove the upstream license.
- `third_party/ohos-napi` is MIT-licensed; see its `LICENSE`. Local change:
  `entry/napi_module.c` registers the module as `haiwaihai`, matching the
  produced `libhaiwaihai.so` filename and the ArkTS import in
  `entry/src/main/ets/common/Mihomo.ets`.
- `third_party/gvisor-ohos` includes its upstream `LICENSE`.
- The app's Go module requirements and checksums are in `go.mod` and `go.sum`.
  `replace` directives point only at the vendored directories above.

The large geographic databases are not stored here; see
`entry/src/main/resources/rawfile/mihomo-geo/` and `THIRD_PARTY_NOTICES.md`.

## Build (OpenHarmony Go 1.26.5 project toolchain)

From `mihomo_core` on Windows with the project Go toolchain configured:

```powershell
$env:GOROOT="$proj\.deps\ohos-go"
$env:GOPATH="$root\_multiref\gopath"
$env:GOMODCACHE="$root\_multiref\gopath\pkg\mod"
$env:GOCACHE="$root\_multiref\gocache-mihomo"
$env:GOTOOLCHAIN='local'
$env:GOPROXY='https://goproxy.cn,direct'
$env:GOOS='openharmony'; $env:GOARCH='arm64'; $env:CGO_ENABLED='1'
$env:CC="$proj\.deps\ohos-cc.cmd"; $env:CXX="$proj\.deps\ohos-cxx.cmd"
$env:CGO_CFLAGS='-O2 -ftls-model=global-dynamic'
$env:CGO_CXXFLAGS='-O2 -ftls-model=global-dynamic'
go build -mod=mod -buildmode=c-shared -tags 'ohos with_gvisor' -trimpath `
  -ldflags='-s -w -X github.com/metacubex/mihomo/constant.Version=v1.17.1' `
  -o libhaiwaihai.so .
```

Copy the resulting library to `entry/libs/arm64-v8a/libhaiwaihai.so`.
The `v1.17.1` string is the version pinned by the original adapter's
`go.mod`/UI; the vendored engine is a separately maintained OpenHarmony fork,
not a bit-for-bit official release archive.
