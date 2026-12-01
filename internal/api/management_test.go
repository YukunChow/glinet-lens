package api_test

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/YukunChow/glinet-lens/internal/api"
	"github.com/YukunChow/glinet-lens/internal/collector"
	"github.com/YukunChow/glinet-lens/internal/store"
)

// Drive the public HTTP endpoints and inspect the requests sent to a simulated GL router.
func TestManagementAPI(t *testing.T) {
	gl := newFakeGL()
	glServer := httptest.NewServer(gl)
	defer glServer.Close()
	st, err := store.New(filepath.Join(t.TempDir(), "management.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err = st.SaveSettings(store.Settings{RouterURL: glServer.URL, RouterPassword: testPassword}); err != nil {
		t.Fatal(err)
	}
	col := collector.NewService(st, nil)
	server := httptest.NewServer(api.NewServer(st, col, nil, nil).Handler())
	defer server.Close()
	h := harness{t: t, url: server.URL, gl: gl}
	type obj = map[string]any
	port := obj{"name": "Web", "id": "one", "src": "wan", "dest": "lan", "src_dport": "8080", "dest_port": "80", "dest_ip": "192.168.8.30", "enabled": true, "proto": "tcp", "extra": "keep me"}
	acl := obj{"name": "Guest", "id": 5, "src": "guest", "dest": "lan", "target": "DROP", "family": "ipv4", "proto": "tcp", "src_ip": []string{""}, "dest_ip": []string{"192.168.8.30"}, "src_port": "", "dest_port": "80", "enabled": true}
	guest := obj{"band": "5G", "guest": 1, "func": "turn_onoff", "enable": true, "week": []int{0, 2}, "turnon_hour": "06", "turnon_min": "00", "turnoff_hour": "20", "turnoff_min": "00"}
	main := obj{"band": "5G", "guest": 0, "func": "turn_onoff", "enable": false}
	qos := false
	var writes []string
	var last obj
	gl.management = func(fn string, args obj) any {
		switch fn {
		case "firewall.get_port_forward_list":
			return obj{"res": []any{port}}
		case "firewall.get_acl_rule_list":
			return []any{acl}
		case "firewall.get_zone_list", "firewall.get_acl_zone_list":
			return obj{"internals": []string{"lan", "wan", "guest"}, "externals": []string{"lan", "wan", "guest"}}
		case "network.get_netnat_config":
			return obj{"enable": false, "actype": 2, "wifi_reload": true, "qos_enabled": qos}
		case "timer.get_reboot":
			return obj{"enable": false, "week": []int{0}, "hour": "22", "min": "10"}
		case "timer.get_wifi":
			return obj{"wifi_func_5g": "turn_onoff", "wifi": []any{main, guest, obj{"band": "5G", "guest": 0, "func": "power_switch", "enable": true}}}
		case "firewall.add_port_forward", "firewall.set_port_forward", "firewall.remove_port_forward", "firewall.order_port_forward",
			"firewall.add_acl_rule", "firewall.edit_acl_rule", "firewall.delete_acl_rule", "firewall.order_acl_rule", "network.set_netnat_config", "timer.set_wifi", "timer.set_reboot":
			writes = append(writes, fn)
			last = args
			return obj{"id": "ok"}
		}
		return nil
	}
	read := func(section string) string {
		t.Helper()
		code, page := h.do("GET", "/api/manage/"+section, nil)
		if code != 200 {
			t.Fatalf("read %s: %d %v", section, code, page)
		}
		return page["revision"].(string)
	}
	apply := func(section, revision string, change obj, wantCode int, wantMethod string) {
		t.Helper()
		before := len(writes)
		change["revision"] = revision
		code, page := h.do("POST", "/api/manage/"+section, change)
		if code != wantCode {
			t.Fatalf("%s %s: %d %v", section, change["operation"], code, page)
		}
		if wantMethod == "" {
			if len(writes) != before {
				t.Fatalf("unexpected write %v", writes[before:])
			}
			return
		}
		if len(writes) != before+1 || writes[before] != wantMethod {
			t.Fatalf("wrong RPC calls: %v", writes[before:])
		}
	}
	f := read("port-forwards")
	v := obj{"name": "Web", "src": "wan", "dest": "lan", "proto": "tcp", "src_dport": "9000-9002", "dest_port": "80", "dest_ip": "192.168.8.30", "enabled": true}
	apply("port-forwards", f, obj{"operation": "create", "value": v}, 200, "firewall.add_port_forward")
	apply("port-forwards", f, obj{"operation": "edit", "id": "one", "value": v}, 200, "firewall.set_port_forward")
	if last["extra"] != "keep me" || last["id"] != "one" {
		t.Fatal("edit lost firmware fields")
	}
	apply("port-forwards", f, obj{"operation": "toggle", "id": "one", "value": obj{"enabled": false}}, 200, "firewall.set_port_forward")
	if last["enabled"] != false || last["src_dport"] != "8080" {
		t.Fatal("toggle modified mapping")
	}
	apply("port-forwards", f, obj{"operation": "order", "ids": []string{"one"}}, 200, "firewall.order_port_forward")
	apply("port-forwards", f, obj{"operation": "order", "ids": []string{"invalid"}}, 400, "")
	apply("port-forwards", f, obj{"operation": "delete", "id": "one"}, 200, "firewall.remove_port_forward")
	if len(last) != 1 || last["id"] != "one" {
		t.Fatal("delete must name exactly one mapping")
	}
	v["dest_port"] = "80-85"
	apply("port-forwards", f, obj{"operation": "create", "value": v}, 400, "")
	port["enabled"] = false
	apply("port-forwards", f, obj{"operation": "delete", "id": "one"}, 409, "")
	a := read("acl")
	av := obj{"name": "Allow SSH", "src": "lan", "dest": "guest", "family": "ipv4", "target": "ACCEPT", "src_ip": []string{"192.168.8.0/24"}, "dest_ip": []string{""}, "proto": "tcp", "src_port": "", "dest_port": "22", "enabled": true}
	apply("acl", a, obj{"operation": "create", "value": av}, 200, "firewall.add_acl_rule")
	apply("acl", a, obj{"operation": "edit", "id": "5", "value": av}, 200, "firewall.edit_acl_rule")
	apply("acl", a, obj{"operation": "toggle", "id": "5", "value": obj{"enabled": false}}, 200, "firewall.edit_acl_rule")
	apply("acl", a, obj{"operation": "order", "ids": []string{"5"}}, 200, "firewall.order_acl_rule")
	apply("acl", a, obj{"operation": "delete", "id": "5"}, 200, "firewall.delete_acl_rule")
	if last["id"] != float64(5) {
		t.Fatal("lost native numeric ID")
	}
	av["src_ip"] = []string{"::1"}
	apply("acl", a, obj{"operation": "create", "value": av}, 400, "")
	saveOn := obj{"operation": "save", "value": obj{"enabled": true}}
	apply("acceleration", read("acceleration"), saveOn, 200, "network.set_netnat_config")
	if last["actype"] != float64(2) || last["wifi_reload"] != true {
		t.Fatal("acceleration mode changed")
	}
	qos = true
	apply("acceleration", read("acceleration"), saveOn, 400, "")
	w := read("wifi-schedules")
	mainChange := obj{"band": "5G", "guest": 0, "func": "turn_onoff", "enable": true, "week": []int{1, 3}, "turnon_hour": "07", "turnon_min": "15", "turnoff_hour": "21", "turnoff_min": "20"}
	apply("wifi-schedules", w, obj{"operation": "save", "value": mainChange}, 200, "timer.set_wifi")
	native := last["wifi"].([]any)
	if len(native) != 2 || !reflect.DeepEqual(normalJSON(mainChange), native[0]) || !reflect.DeepEqual(normalJSON(guest), native[1]) {
		t.Fatalf("band save lost companion settings: %v", last)
	}
	mainChange["band"] = "6G"
	apply("wifi-schedules", w, obj{"operation": "save", "value": mainChange}, 400, "")
	r := read("reboot-schedule")
	apply("reboot-schedule", r, obj{"operation": "save", "value": obj{"enable": true, "week": []int{0, 6}, "hour": "02", "min": "30"}}, 200, "timer.set_reboot")
	apply("reboot-schedule", r, obj{"operation": "save", "value": obj{"enable": true, "week": []int{7}, "hour": "02", "min": "30"}}, 400, "")
	apply("reboot-schedule", r, obj{"operation": "save", "value": obj{"enable": false}}, 200, "timer.set_reboot")
	if len(last) != 1 || last["enable"] != false {
		t.Fatal("disable must only change enable")
	}
}
func normalJSON(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}
