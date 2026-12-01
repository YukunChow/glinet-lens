package router

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

type FirewallRules struct {
	Rules []map[string]any `json:"rules"`
	Zones struct {
		External []string `json:"externals"`
		Internal []string `json:"internals"`
	} `json:"zones"`
}

type firewallMethods struct{ list, zones, add, edit, remove, order string }

var ruleMethods = map[string]firewallMethods{
	"port-forwards": {"get_port_forward_list", "get_zone_list", "add_port_forward", "set_port_forward", "remove_port_forward", "order_port_forward"},
	"acl":           {"get_acl_rule_list", "get_acl_zone_list", "add_acl_rule", "edit_acl_rule", "delete_acl_rule", "order_acl_rule"},
}

func (c *Client) firewallRules(ctx context.Context, section string) (FirewallRules, error) {
	var page FirewallRules
	methods := ruleMethods[section]
	if section == "port-forwards" {
		var list struct {
			Rules []map[string]any `json:"res"`
		}
		if err := c.managementCall(ctx, "firewall", methods.list, nil, &list); err != nil {
			return page, err
		}
		page.Rules = list.Rules
	} else if err := c.managementCall(ctx, "firewall", methods.list, nil, &page.Rules); err != nil {
		return page, err
	}
	if page.Rules == nil {
		return page, errors.New("固件未返回防火墙规则列表")
	}
	err := c.managementCall(ctx, "firewall", methods.zones, nil, &page.Zones)
	if err == nil && (page.Zones.External == nil || page.Zones.Internal == nil) {
		err = errors.New("固件未返回防火墙区域")
	}
	return page, err
}

type ruleBase struct {
	Name     string `json:"name"`
	Src      string `json:"src"`
	Dest     string `json:"dest"`
	Protocol string `json:"proto"`
	Enabled  *bool  `json:"enabled"`
}
type ForwardRule struct {
	ruleBase
	ExternalPort string `json:"src_dport"`
	IP           string `json:"dest_ip"`
	Port         string `json:"dest_port"`
}
type ACLRule struct {
	ruleBase
	Family    string   `json:"family"`
	Target    string   `json:"target"`
	SourceIPs []string `json:"src_ip"`
	DestIPs   []string `json:"dest_ip"`
	SrcPort   *string  `json:"src_port,omitempty"`
	DestPort  *string  `json:"dest_port,omitempty"`
}

func (page FirewallRules) validateBase(b ruleBase) error {
	if b.Enabled == nil || !slices.Contains(page.Zones.External, b.Src) || !slices.Contains(page.Zones.Internal, b.Dest) {
		return invalid("请选择有效的区域和启用状态")
	}
	return nil
}

// portSpan returns the distance between the endpoints. A single port has span zero.
func portSpan(s string) (int, bool) {
	first, last, ranged := strings.Cut(s, "-")
	a, err := strconv.ParseUint(first, 10, 16)
	if err != nil || a == 0 {
		return 0, false
	}
	if !ranged {
		return 0, true
	}
	b, err := strconv.ParseUint(last, 10, 16)
	if err != nil || b <= a {
		return 0, false
	}
	return int(b - a), true
}
func (page FirewallRules) validateForward(f ForwardRule) error {
	if err := page.validateBase(f.ruleBase); err != nil {
		return err
	}
	ip, err := netip.ParseAddr(f.IP)
	if err != nil || !ip.Is4() {
		return invalid("转发目标需要 IPv4 地址")
	}
	if !slices.Contains([]string{"tcp", "udp", "tcp udp"}, f.Protocol) || f.Name == "DMZ" {
		return invalid("无效的映射协议或名称")
	}
	src, a := portSpan(f.ExternalPort)
	dest, b := portSpan(f.Port)
	if !a || !b || src > 99 || dest > 99 || dest > 0 && src != dest {
		return invalid("端口须为 1–65535，每段最多 100 个，内部端口范围须与外部等长")
	}
	return nil
}
func (page FirewallRules) validateACL(a ACLRule, id string) error {
	if err := page.validateBase(a.ruleBase); err != nil {
		return err
	}
	if strings.TrimSpace(a.Name) == "" || len(a.Name) > 32 {
		return invalid("访问规则名称须为 1–32 字节")
	}
	for _, r := range page.Rules {
		if fmt.Sprint(r["id"]) != id && r["name"] == a.Name {
			return invalid("规则名称已存在")
		}
	}
	if !slices.Contains([]string{"ACCEPT", "DROP"}, a.Target) || !slices.Contains([]string{"ipv4", "ipv6", "ipv4 ipv6"}, a.Family) {
		return invalid("请选择有效的动作和 IP 版本")
	}
	if !slices.Contains([]string{"", "tcp", "udp", "tcp udp", "icmp"}, a.Protocol) {
		return invalid("无效的访问规则协议")
	}
	for _, port := range []*string{a.SrcPort, a.DestPort} {
		if port != nil && *port != "" {
			if _, ok := portSpan(*port); !ok || a.Protocol == "" || a.Protocol == "icmp" {
				return invalid("此协议或端口范围无效")
			}
		}
	}
	for _, ips := range [][]string{a.SourceIPs, a.DestIPs} {
		if len(ips) == 0 {
			return invalid("缺少地址匹配条件")
		}
		for _, raw := range ips {
			if raw == "" && len(ips) == 1 {
				continue
			}
			ip, err := netip.ParseAddr(raw)
			if err != nil {
				prefix, e := netip.ParsePrefix(raw)
				if e != nil {
					return invalid("请输入有效的 IP 地址或 CIDR 网段")
				}
				ip = prefix.Addr()
			}
			if ip.Zone() != "" || ip.Is4() && a.Family == "ipv6" || ip.Is6() && a.Family == "ipv4" {
				return invalid("地址与 IP 版本不一致")
			}
		}
	}
	return nil
}

func (c *Client) changeFirewall(ctx context.Context, section string, page FirewallRules, m ManagementChange) error {
	methods := ruleMethods[section]
	byID := make(map[string]map[string]any, len(page.Rules))
	for _, r := range page.Rules {
		var id string
		switch value := r["id"].(type) {
		case string:
			id = value
		case float64:
			id = fmt.Sprint(value)
		}
		if id == "" || byID[id] != nil {
			return errors.New("固件返回了无效的规则标识")
		}
		byID[id] = r
	}
	existing := byID[m.ID]
	if m.Operation != "create" && m.Operation != "order" && existing == nil {
		return invalid("规则不存在")
	}
	var method string
	var params any
	switch m.Operation {
	case "create", "edit":
		var fields any
		if section == "port-forwards" {
			var f ForwardRule
			if err := decodeValue(m.Value, &f); err != nil {
				return err
			}
			if err := page.validateForward(f); err != nil {
				return err
			}
			fields = f
		} else {
			var a ACLRule
			if err := decodeValue(m.Value, &a); err != nil {
				return err
			}
			if err := page.validateACL(a, m.ID); err != nil {
				return err
			}
			fields = a
		}
		payload := map[string]any{}
		method = methods.add
		if m.Operation == "edit" {
			payload = existing
			method = methods.edit
			// The GL editor omits these fields for ICMP and all protocols.
			if section == "acl" {
				delete(payload, "src_port")
				delete(payload, "dest_port")
			}
		} else if m.ID != "" {
			return invalid("新增规则不能指定 ID")
		}
		raw, err := json.Marshal(fields)
		if err != nil {
			return err
		}
		if err = json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		params = payload
	case "toggle":
		enabled, err := m.enabled("toggle")
		if err != nil {
			return err
		}
		existing["enabled"] = enabled
		method, params = methods.edit, existing
	case "delete":
		method, params = methods.remove, map[string]any{"id": existing["id"]}
	case "order":
		if len(m.IDs) != len(byID) {
			return invalid("排序必须包含全部规则")
		}
		nativeIDs := make([]any, 0, len(m.IDs))
		for _, id := range m.IDs {
			if byID[id] == nil {
				return invalid("排序包含未知或重复的规则")
			}
			nativeIDs = append(nativeIDs, byID[id]["id"])
			delete(byID, id)
		}
		method, params = methods.order, map[string]any{"id_list": nativeIDs}
	default:
		return invalid("未知的防火墙操作")
	}
	return c.managementCall(ctx, "firewall", method, params, nil)
}
