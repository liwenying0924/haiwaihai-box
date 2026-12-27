package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// sniffProfileText identifies the response format without trusting its URL or
// Content-Type. It is intentionally read-only: imported content still has to
// pass validateProfile / convertProfileText and libbox.CheckConfig.
func sniffProfileText(raw string) string {
	text := strings.TrimSpace(strings.TrimPrefix(raw, "\uFEFF"))
	if text == "" {
		return "空响应 · 服务器没有返回任何内容"
	}
	lower := strings.ToLower(text)

	if strings.HasPrefix(text, "{") || strings.HasPrefix(text, "[") {
		var root map[string]json.RawMessage
		if json.Unmarshal([]byte(text), &root) == nil {
			if _, ok := root["outbounds"]; ok {
				return sniffSingBoxJSON(root)
			}
			if _, ok := root["endpoints"]; ok {
				return sniffSingBoxJSON(root)
			}
			if _, ok := root["proxies"]; ok {
				return sniffClashText(text, "Clash JSON")
			}
			return "JSON 响应 · 未发现 sing-box 的 outbounds/endpoints 或 Clash 的 proxies（可能是服务商错误信息）"
		}
	}

	if looksLikeClashSubscription(text) {
		return sniffClashText(text, "Clash YAML")
	}
	if looksLikeOpenVPNProfile(lower) {
		return "OpenVPN .ovpn 原始配置 · 暂不支持自动转换（需要 sing-box JSON 的 openvpn-client endpoint）"
	}
	if strings.HasPrefix(lower, "<!doctype html") || strings.HasPrefix(lower, "<html") ||
		(strings.Contains(lower, "<html") && strings.Contains(lower, "</html>")) {
		if strings.Contains(lower, "anyconnect") || strings.Contains(lower, "openconnect") {
			return "OpenConnect / AnyConnect 登录页面 · 需要网关地址、账号及认证，无法从页面自动生成 endpoint"
		}
		return "HTML/错误页面 · 未识别到节点配置（可能订阅失效、需要登录或被服务商拒绝）"
	}
	if schemes := countSubscriptionSchemes(text); len(schemes) > 0 {
		return sniffUriText(text, "节点 URI 列表", schemes)
	}
	if decoded, err := decodeBase64Flexible(text); err == nil {
		if schemes := countSubscriptionSchemes(string(decoded)); len(schemes) > 0 {
			return sniffUriText(string(decoded), "Base64 节点列表", schemes)
		}
	}
	return "未识别的配置格式 · 未发现 sing-box、Clash、节点链接或 OpenVPN 特征"
}

func sniffSingBoxJSON(root map[string]json.RawMessage) string {
	type entry struct {
		Type string `json:"type"`
	}
	var outbounds, endpoints []entry
	_ = json.Unmarshal(root["outbounds"], &outbounds)
	_ = json.Unmarshal(root["endpoints"], &endpoints)
	counts := map[string]int{}
	for _, item := range append(outbounds, endpoints...) {
		kind := strings.ToLower(strings.TrimSpace(item.Type))
		switch kind {
		case "", "selector", "urltest", "direct", "block", "dns":
			continue
		}
		counts[protocolLabel(kind)]++
	}
	if len(counts) == 0 {
		return "sing-box JSON · 未发现代理节点或 tunnel endpoint"
	}
	return "sing-box JSON · 协议：" + formatProtocolCounts(counts)
}

var clashConvertibleProxyTypes = map[string]bool{
	"ss": true, "vmess": true, "vless": true, "trojan": true,
	"socks5": true, "http": true, "hysteria": true, "hysteria2": true,
	"wireguard": true, "tuic": true, "anytls": true,
}

func sniffClashText(text, format string) string {
	var doc clashSubscription
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return format + " · YAML 解析失败，未识别到可用代理组"
	}
	counts := map[string]int{}
	unsupported := map[string]int{}
	hints := 0
	for _, proxy := range doc.Proxies {
		name := strings.TrimSpace(proxy.Name)
		if name == "" || clashInfoNodePattern.MatchString(name) {
			hints++
			continue
		}
		kind := strings.ToLower(strings.TrimSpace(proxy.Type))
		label := protocolLabel(kind)
		counts[label]++
		if !clashConvertibleProxyTypes[kind] {
			unsupported[label]++
		}
	}
	parts := []string{format}
	if len(counts) == 0 {
		parts = append(parts, "未发现真实节点")
	} else {
		parts = append(parts, "协议："+formatProtocolCounts(counts))
	}
	if len(doc.Groups) > 0 {
		parts = append(parts, fmt.Sprintf("代理组 %d 个", len(doc.Groups)))
	}
	if hints > 0 {
		parts = append(parts, fmt.Sprintf("提示项 %d 个已忽略", hints))
	}
	if len(unsupported) > 0 {
		parts = append(parts, "暂不支持自动转换："+formatProtocolCounts(unsupported))
	}
	return strings.Join(parts, " · ")
}

func sniffUriText(text, format string, schemes map[string]int) string {
	supportedCounts := map[string]int{}
	unsupported := map[string]int{}
	for scheme, count := range schemes {
		label := uriProtocolLabel(scheme)
		if uriConvertibleSchemes[scheme] {
			supportedCounts[label] += count
		} else {
			unsupported[label] += count
		}
	}
	parts := []string{format}
	if len(supportedCounts) > 0 {
		parts = append(parts, "可转换协议："+formatProtocolCounts(supportedCounts))
	}
	if len(unsupported) > 0 {
		parts = append(parts, "暂不支持自动转换："+formatProtocolCounts(unsupported))
	}
	if len(supportedCounts) == 0 {
		parts = append(parts, "未发现可转换节点")
	}
	return strings.Join(parts, " · ")
}

var uriConvertibleSchemes = map[string]bool{
	"vless": true, "vmess": true, "trojan": true, "ss": true,
	"hy2": true, "hysteria2": true, "tuic": true,
}

func countSubscriptionSchemes(text string) map[string]int {
	counts := map[string]int{}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		index := strings.Index(line, "://")
		if index <= 0 || index > 24 {
			continue
		}
		scheme := strings.ToLower(line[:index])
		if uriProtocolLabel(scheme) != "" {
			counts[scheme]++
		}
	}
	return counts
}

func formatProtocolCounts(counts map[string]int) string {
	labels := make([]string, 0, len(counts))
	for label := range counts {
		labels = append(labels, label)
	}
	sort.Slice(labels, func(i, j int) bool {
		if counts[labels[i]] != counts[labels[j]] {
			return counts[labels[i]] > counts[labels[j]]
		}
		return labels[i] < labels[j]
	})
	parts := make([]string, 0, len(labels))
	for _, label := range labels {
		parts = append(parts, fmt.Sprintf("%s×%d", label, counts[label]))
	}
	return strings.Join(parts, "、")
}

func protocolLabel(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "ss", "shadowsocks":
		return "Shadowsocks"
	case "ssr":
		return "ShadowsocksR"
	case "vmess":
		return "VMess"
	case "vless":
		return "VLESS"
	case "trojan":
		return "Trojan"
	case "hysteria":
		return "Hysteria"
	case "hy2", "hysteria2":
		return "Hysteria2"
	case "tuic":
		return "TUIC"
	case "anytls":
		return "AnyTLS"
	case "wireguard":
		return "WireGuard"
	case "openvpn", "openvpn-client":
		return "OpenVPN"
	case "openconnect", "anyconnect":
		return "OpenConnect"
	case "socks", "socks5":
		return "SOCKS5"
	case "http":
		return "HTTP"
	case "ssh":
		return "SSH"
	case "tailscale":
		return "Tailscale"
	case "tor":
		return "Tor"
	default:
		if strings.TrimSpace(kind) == "" {
			return "未知协议"
		}
		return strings.TrimSpace(kind)
	}
}

func uriProtocolLabel(scheme string) string {
	switch strings.ToLower(scheme) {
	case "ss":
		return "Shadowsocks"
	case "ssr":
		return "ShadowsocksR"
	case "vmess":
		return "VMess"
	case "vless":
		return "VLESS"
	case "trojan":
		return "Trojan"
	case "hysteria":
		return "Hysteria"
	case "hy2", "hysteria2":
		return "Hysteria2"
	case "tuic":
		return "TUIC"
	case "anytls":
		return "AnyTLS"
	case "wireguard":
		return "WireGuard"
	case "socks", "socks5":
		return "SOCKS5"
	case "http":
		return "HTTP"
	default:
		return ""
	}
}

func looksLikeOpenVPNProfile(lower string) bool {
	score := 0
	if strings.Contains(lower, "<ca>") || strings.Contains(lower, "<cert>") {
		score += 2
	}
	for _, line := range strings.Split(lower, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "client", line == "dev tun", line == "dev tap":
			score++
		case strings.HasPrefix(line, "remote "), strings.HasPrefix(line, "remote-cert-tls "),
			strings.HasPrefix(line, "auth-user-pass"), strings.HasPrefix(line, "proto "),
			strings.HasPrefix(line, "pull"), strings.HasPrefix(line, "tls-client"):
			score++
		}
	}
	return score >= 3
}
