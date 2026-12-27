//go:build cgo && ohos

package main

import (
	"encoding/json"

	napi "github.com/likuai2010/ohos-napi"
	"github.com/likuai2010/ohos-napi/entry"
	"github.com/likuai2010/ohos-napi/js"
)

func main() {}

func init() {
	entry.Export("initCore", js.AsCallback(napiInit))
	entry.Export("startCore", js.AsCallback(napiStart))
	entry.Export("stopCore", js.AsCallback(napiStop))
	entry.Export("getCoreStatus", js.AsCallback(napiStatus))
	entry.Export("notifyProtected", js.AsCallback(napiProtected))
}

func napiInit(env js.Env, _ js.Value, args []js.Value) any {
	if len(args) == 0 {
		return "initCore: missing home directory"
	}
	homeDir, _ := napi.GetValueStringUtf8(env.Env, args[0].Value)
	return errorText(Init(homeDir))
}

func napiStart(env js.Env, _ js.Value, args []js.Value) any {
	if len(args) < 3 {
		return "startCore: expected fd, options JSON, and protect callback"
	}
	rawFD, _ := napi.GetValueInt32(env.Env, args[0].Value)
	rawOptions, _ := napi.GetValueStringUtf8(env.Env, args[1].Value)
	var options StartOptions
	if err := json.Unmarshal([]byte(rawOptions), &options); err != nil {
		return "startCore: invalid options JSON: " + err.Error()
	}

	pending := env.NewPromise()
	callback := env.CreateThreadsafeFunction(args[2], "startCore")
	go func() {
		// ArkTS has to keep servicing the protect callback while the engine
		// initializes, so bind it from this goroutine and resolve the promise.
		err := Start(int(rawFD), options, func(id int64, fd int64) {
			callback.Call(env.ValueOf(id), env.ValueOf(fd))
		})
		pending.Resolve(errorText(err))
	}()
	return pending
}

func napiStop(_ js.Env, _ js.Value, _ []js.Value) any {
	Stop()
	return nil
}

func napiStatus(_ js.Env, _ js.Value, _ []js.Value) any {
	return GetStatus()
}

func napiProtected(env js.Env, _ js.Value, args []js.Value) any {
	if len(args) > 0 {
		id, _ := napi.GetValueInt32(env.Env, args[0].Value)
		NotifyProtected(int64(id))
	}
	return nil
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
