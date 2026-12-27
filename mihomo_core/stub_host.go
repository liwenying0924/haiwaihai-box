//go:build !ohos

package main

// Host-side stub so `go test` and `go vet` can type-check the adapter on a
// normal Go toolchain. The HarmonyOS exports live in napi.go.
func main() {}
