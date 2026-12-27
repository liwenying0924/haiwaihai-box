package main

// Haiwaihai.box's HarmonyOS Mihomo adapter.
//
// This file is original project code licensed GPL-3.0-or-later. It drives the
// vendored GPL-3.0 Mihomo engine using an already-created HarmonyOS VPN TUN
// descriptor. The adapter owns no proxy protocol implementation.

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/metacubex/mihomo/adapter/inbound"
	"github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub"
	"github.com/metacubex/mihomo/hub/executor"
	"github.com/metacubex/mihomo/hub/route"
	"github.com/metacubex/mihomo/listener"
	"github.com/metacubex/mihomo/listener/config"
	"github.com/metacubex/mihomo/listener/sing_tun"
	"github.com/metacubex/mihomo/log"
	"github.com/metacubex/mihomo/tunnel"
)

// StartOptions mirrors the JSON sent by Mihomo.ets. The addresses must match
// the addresses installed on the VPN connection by the ArkTS extension.
type StartOptions struct {
	ConfigPath     string   `json:"configPath"`
	ControllerAddr string   `json:"controllerAddr"`
	Secret         string   `json:"secret"`
	MTU            uint32   `json:"mtu"`
	TunIPv4        string   `json:"tunIPv4"`
	TunIPv6        string   `json:"tunIPv6"`
	DNSHijack      []string `json:"dnsHijack"`
}

// Status is serialized for getCoreStatus() in the ArkTS layer.
type Status struct {
	Running   bool   `json:"running"`
	StartedAt int64  `json:"startedAt"`
	Version   string `json:"version"`
	Error     string `json:"error"`
	Stage     string `json:"stage,omitempty"`
}

var (
	runtimeGuard sync.Mutex
	runtimePhase atomic.Value
	running      bool
	startedAt    time.Time
	lastError    string
	tunHandle    *sing_tun.Listener
)

func changePhase(value string) { runtimePhase.Store(value) }

func currentPhase() string {
	value := runtimePhase.Load()
	if value == nil {
		return ""
	}
	text, _ := value.(string)
	return text
}

func Init(homeDir string) error {
	if homeDir != "" {
		constant.SetHomeDir(homeDir)
	}
	return nil
}

func failStart(format string, args ...any) error {
	err := fmt.Errorf(format, args...)
	lastError = err.Error()
	changePhase("failed")
	return err
}

func Start(tunFD int, opts StartOptions, protect func(id int64, fd int64)) error {
	runtimeGuard.Lock()
	defer runtimeGuard.Unlock()

	if running {
		return fmt.Errorf("core already running")
	}
	changePhase("parse-config")
	lastError = ""
	if opts.ConfigPath == "" {
		return failStart("config path is empty")
	}
	if opts.TunIPv4 == "" {
		return failStart("tun ipv4 address is empty")
	}
	if protect == nil {
		return failStart("protect callback is nil")
	}

	fdProtection.begin(protect)
	changePhase("parsing-config")
	cfg, err := executor.ParseWithPath(opts.ConfigPath)
	if err != nil {
		fdProtection.end()
		return failStart("parse config: %w", err)
	}
	changePhase("config-parsed")

	if opts.ControllerAddr != "" {
		cfg.Controller.ExternalController = opts.ControllerAddr
	}
	if opts.Secret != "" {
		cfg.Controller.Secret = opts.Secret
	}

	// The mobile embedding leaves inbound listeners to its host. Apply the
	// same allow/skip-auth policy that the config parser produced before
	// starting that listener ourselves.
	inbound.SetSkipAuthPrefixes(cfg.General.SkipAuthPrefixes)
	inbound.SetAllowedIPs(cfg.General.LanAllowedIPs)
	inbound.SetDisAllowedIPs(cfg.General.LanDisAllowedIPs)
	hub.ApplyConfig(cfg)
	changePhase("hub-applied")
	listener.SetAllowLan(cfg.General.AllowLan)
	listener.SetBindAddress(cfg.General.BindAddress)
	listener.ReCreateMixed(cfg.General.MixedPort, tunnel.Tunnel)
	changePhase("mixed-started")

	v4, err := netip.ParsePrefix(opts.TunIPv4)
	if err != nil {
		stopLocked()
		return failStart("invalid tun ipv4: %w", err)
	}
	var v6 []netip.Prefix
	if opts.TunIPv6 != "" {
		parsed, parseErr := netip.ParsePrefix(opts.TunIPv6)
		if parseErr != nil {
			stopLocked()
			return failStart("invalid tun ipv6: %w", parseErr)
		}
		v6 = append(v6, parsed)
	}
	mtu := opts.MTU
	if mtu == 0 {
		mtu = 9000
	}
	hijack := opts.DNSHijack
	if len(hijack) == 0 {
		hijack = []string{"172.19.0.2:53"}
	}

	changePhase("creating-tun")
	listenerHandle, err := sing_tun.New(config.Tun{
		Enable:              true,
		Device:              "haiwaihai-tun",
		Stack:               constant.TunGvisor,
		DNSHijack:           hijack,
		AutoRoute:           false,
		AutoDetectInterface: false,
		Inet4Address:        []netip.Prefix{v4},
		Inet6Address:        v6,
		MTU:                 mtu,
		FileDescriptor:      tunFD,
	}, tunnel.Tunnel)
	if err != nil {
		stopLocked()
		return failStart("start tun: %w", err)
	}
	tunHandle = listenerHandle
	running = true
	startedAt = time.Now()
	changePhase("ready")
	log.Infoln("Haiwaihai.box Mihomo core started, tun address: %v", listenerHandle.Address())
	return nil
}

func Stop() {
	runtimeGuard.Lock()
	defer runtimeGuard.Unlock()
	stopLocked()
}

func stopLocked() {
	if tunHandle != nil {
		_ = tunHandle.Close()
		tunHandle = nil
	}
	running = false
	startedAt = time.Time{}
	listener.StopListener()
	executor.Shutdown()
	route.ReCreateServer(&route.Config{})
	fdProtection.end()
	changePhase("stopped")
}

func GetStatus() string {
	phase := currentPhase()
	if phase != "" && phase != "ready" && phase != "stopped" && phase != "failed" {
		// A non-terminal phase can be observed while Start holds the lock.
		data, _ := json.Marshal(Status{Version: constant.Version, Stage: phase})
		return string(data)
	}
	runtimeGuard.Lock()
	defer runtimeGuard.Unlock()
	status := Status{Running: running, Version: constant.Version, Error: lastError, Stage: phase}
	if !startedAt.IsZero() {
		status.StartedAt = startedAt.UnixMilli()
	}
	data, _ := json.Marshal(status)
	return string(data)
}
