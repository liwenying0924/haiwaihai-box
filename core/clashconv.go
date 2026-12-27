package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/sagernet/sing-box/experimental/libbox"
	"github.com/xmdhs/clash2singbox/convert"
	"github.com/xmdhs/clash2singbox/model"
	"github.com/xmdhs/clash2singbox/model/clash"
	"gopkg.in/yaml.v3"
)

// Clash subscriptions are not sing-box configurations. Keep the conversion
// deliberately small and local: node conversion is delegated to the MIT
// licensed clash2singbox library, while proxy groups and route.final are built
// here so the result still goes through normalizeConfig and libbox.CheckConfig.

type clashGroupSpec struct {
	Name      string   `yaml:"name"`
	Type      string   `yaml:"type"`
	Proxies   []string `yaml:"proxies"`
	URL       string   `yaml:"url"`
	Interval  any      `yaml:"interval"`
	Tolerance any      `yaml:"tolerance"`
}

type clashSubscription struct {
	Proxies []clash.Proxies  `yaml:"proxies"`
	Groups  []clashGroupSpec `yaml:"proxy-groups"`
}

var clashInfoNodePattern = regexp.MustCompile(`(?i)(剩余流量|到期时间|套餐到期|过期时间|重置剩余|距离下次|官网|最新网址|更新订阅|使用说明|流量重置|traffic|expire)`)

func looksLikeClashSubscription(text string) bool {
	if hasSupportedScheme(text) {
		return false
	}
	if strings.Contains(text, `"proxies"`) {
		return true
	}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "proxies:") || strings.HasPrefix(trimmed, "proxy-groups:") {
			return true
		}
	}
	return false
}

func clashDuration(value any) string {
	if value == nil {
		return ""
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "" || text == "<nil>" {
		return ""
	}
	if seconds, err := strconv.Atoi(text); err == nil && seconds > 0 {
		return strconv.Itoa(seconds) + "s"
	}
	return text
}

func clashTolerance(value any) int {
	if value == nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(value)))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func singboxGroupType(clashType string) string {
	switch strings.ToLower(strings.TrimSpace(clashType)) {
	case "select":
		return "selector"
	case "url-test", "fallback":
		// sing-box 1.14 has no fallback outbound. URLTest is the closest
		// available health-checked group and keeps the user's group usable.
		return "urltest"
	default:
		return ""
	}
}

func clashGroupMembers(spec clashGroupSpec, tagSet map[string]bool, acceptedGroups map[string]bool) []string {
	members := make([]string, 0, len(spec.Proxies))
	seen := make(map[string]bool)
	for _, ref := range spec.Proxies {
		name := strings.TrimSpace(ref)
		if name == "" || seen[name] {
			continue
		}
		if !tagSet[name] && !acceptedGroups[name] && !strings.EqualFold(name, "DIRECT") {
			continue
		}
		if strings.EqualFold(name, "DIRECT") && !tagSet[name] {
			name = "DIRECT"
		}
		seen[name] = true
		members = append(members, name)
	}
	return members
}

func convertClashSubscription(raw string) (string, int, error) {
	var doc clashSubscription
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return "", 0, fmt.Errorf("不是有效 Clash YAML: %w", err)
	}
	if len(doc.Proxies) == 0 {
		return "", 0, errors.New("Clash 配置里没有 proxies")
	}
	proxies := make([]clash.Proxies, 0, len(doc.Proxies))
	for _, proxy := range doc.Proxies {
		name := strings.TrimSpace(proxy.Name)
		if name == "" || clashInfoNodePattern.MatchString(name) {
			continue
		}
		proxies = append(proxies, proxy)
	}
	if len(proxies) == 0 {
		return "", 0, errors.New("Clash 配置中没有可用的真实节点")
	}

	// Clash2sing only converts proxy entries here (plus WireGuard endpoints).
	// Relay groups are intentionally not requested; normal groups are rebuilt
	// below as native sing-box selector / urltest outbounds.
	clashConfig := clash.Clash{Proxies: proxies}
	converted, endpoints, conversionErr := convert.Clash2sing(clashConfig, model.SINGLATEST)
	if len(converted) == 0 && len(endpoints) == 0 {
		if conversionErr != nil {
			return "", 0, fmt.Errorf("Clash 节点转换失败: %w", conversionErr)
		}
		return "", 0, errors.New("Clash 配置中没有受支持的节点")
	}

	var nodeOutbounds []map[string]any
	encodedNodes, err := json.Marshal(converted)
	if err != nil {
		return "", 0, err
	}
	if err := json.Unmarshal(encodedNodes, &nodeOutbounds); err != nil {
		return "", 0, err
	}
	var endpointOutbounds []map[string]any
	if len(endpoints) > 0 {
		encodedEndpoints, err := json.Marshal(endpoints)
		if err != nil {
			return "", 0, err
		}
		if err := json.Unmarshal(encodedEndpoints, &endpointOutbounds); err != nil {
			return "", 0, err
		}
	}

	tagSet := make(map[string]bool)
	uniqueNodes := make([]map[string]any, 0, len(nodeOutbounds))
	for _, node := range nodeOutbounds {
		tag, _ := node["tag"].(string)
		if tag == "" || tagSet[tag] {
			continue
		}
		tagSet[tag] = true
		uniqueNodes = append(uniqueNodes, node)
	}
	uniqueEndpoints := make([]map[string]any, 0, len(endpointOutbounds))
	for _, endpoint := range endpointOutbounds {
		tag, _ := endpoint["tag"].(string)
		if tag == "" || tagSet[tag] {
			continue
		}
		tagSet[tag] = true
		uniqueEndpoints = append(uniqueEndpoints, endpoint)
	}
	if len(tagSet) == 0 {
		return "", 0, errors.New("Clash 节点转换结果为空")
	}

	acceptedGroups := make(map[string]bool)
	for {
		changed := false
		for _, group := range doc.Groups {
			name := strings.TrimSpace(group.Name)
			if name == "" || acceptedGroups[name] || tagSet[name] || singboxGroupType(group.Type) == "" {
				continue
			}
			if len(clashGroupMembers(group, tagSet, acceptedGroups)) == 0 {
				continue
			}
			acceptedGroups[name] = true
			changed = true
		}
		if !changed {
			break
		}
	}

	outbounds := make([]map[string]any, 0, len(uniqueNodes)+len(uniqueEndpoints)+len(acceptedGroups)+1)
	finalTag := ""
	usedDirect := false
	for _, group := range doc.Groups {
		name := strings.TrimSpace(group.Name)
		if !acceptedGroups[name] {
			continue
		}
		members := clashGroupMembers(group, tagSet, acceptedGroups)
		groupType := singboxGroupType(group.Type)
		outbound := map[string]any{
			"type":      groupType,
			"tag":       name,
			"outbounds": members,
		}
		if groupType == "urltest" {
			url := strings.TrimSpace(group.URL)
			if url == "" {
				url = "https://www.gstatic.com/generate_204"
			}
			interval := clashDuration(group.Interval)
			if interval == "" {
				interval = "3m"
			}
			outbound["url"] = url
			outbound["interval"] = interval
			// sing-box requires interval <= idle_timeout. Clash subscriptions
			// often use 2h/24h intervals, which exceed the 30m default.
			outbound["idle_timeout"] = interval
			if tolerance := clashTolerance(group.Tolerance); tolerance > 0 {
				outbound["tolerance"] = tolerance
			}
		}
		if finalTag == "" && strings.EqualFold(strings.TrimSpace(group.Type), "select") {
			finalTag = name
		}
		outbounds = append(outbounds, outbound)
		// Keep a direct outbound if a provider explicitly places DIRECT in a
		// selector/url-test list. The name cannot collide with a real node tag
		// because tagSet would already have accepted that node.
		for _, member := range members {
			if member == "DIRECT" && !tagSet["DIRECT"] {
				usedDirect = true
			}
		}
	}
	// DIRECT entries are kept only when they are actual node tags or explicitly
	// allowed. Clash's built-in DIRECT is not in proxies, so add it if needed.
	if usedDirect {
		outbounds = append(outbounds, map[string]any{"type": "direct", "tag": "DIRECT"})
	}

	outbounds = append(outbounds, uniqueEndpoints...)
	outbounds = append(outbounds, uniqueNodes...)
	if finalTag == "" {
		if len(uniqueNodes) > 0 {
			finalTag, _ = uniqueNodes[0]["tag"].(string)
		} else if len(uniqueEndpoints) > 0 {
			finalTag, _ = uniqueEndpoints[0]["tag"].(string)
		}
	}
	if finalTag == "" {
		return "", 0, errors.New("Clash 配置没有可用的出口")
	}
	profile := map[string]any{
		"outbounds": outbounds,
		"route": map[string]any{
			"final": finalTag,
			// Proxy server names (common in Clash subscriptions) must be
			// resolved without going through the proxy that is being dialed.
			// Keep normal DNS on the proxied resolver, but give outbound
			// server-name resolution a direct bootstrap resolver.
			"default_domain_resolver": map[string]any{"server": "bootstrap-dns"},
		},
		"dns": map[string]any{
			"servers": []any{
				map[string]any{
					"type":   "udp",
					"tag":    "bootstrap-dns",
					"server": "223.5.5.5",
				},
				map[string]any{
					"type":   "https",
					"tag":    "remote-dns",
					"server": "223.5.5.5",
					"path":   "/dns-query",
					"tls": map[string]any{
						"enabled":     true,
						"server_name": "dns.alidns.com",
					},
					"detour": finalTag,
				},
			},
			"final":    "remote-dns",
			"strategy": "prefer_ipv4",
		},
	}
	encoded, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return "", 0, err
	}
	normalized, err := normalizeConfig(string(encoded))
	if err != nil {
		return "", 0, fmt.Errorf("生成的配置规范化失败: %w", err)
	}
	if err := libbox.CheckConfig(normalized); err != nil {
		return "", 0, fmt.Errorf("生成的配置未通过 sing-box 校验: %w", err)
	}
	return string(encoded), len(uniqueNodes) + len(uniqueEndpoints), nil
}
