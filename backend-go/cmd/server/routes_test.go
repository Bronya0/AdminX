package main

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"adminx/internal/model"
	"github.com/google/uuid"
)

// 以当前生产注册表为准；新增接口时必须一起增加成功场景。
func TestRegisteredRoutes(t *testing.T) {
	a := newAPI(t)
	a.get("common/ping/")
	if a.get("common/health/").(object)["db"] != "up" {
		t.Fatal("database unavailable")
	}
	a.get("common/site-info/")
	a.get("common/theme/")
	if !strings.HasPrefix(a.get("captcha/captcha/").(object)["image"].(string), "data:image/png;base64,") {
		t.Fatal("missing captcha PNG")
	}
	// 由测试数据提供一次性样例，不依赖真实用户、外部账号或 Redis。
	challenge := func() object {
		row := model.CaptchaCode{ID: uuid.NewString(), Answer: "abcd", ExpiresAt: time.Now().Add(time.Minute)}
		if err := a.db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
		return object{"captcha_id": row.ID, "captcha_text": row.Answer}
	}
	a.post("captcha/captcha/verify/", challenge())
	login := challenge()
	login["username"] = "suite"
	login["password"] = a.password
	auth := a.post("accounts/login/", login).(object)
	refreshed := a.post("accounts/refresh/", object{"refresh": auth["refresh"]}).(object)
	a.token = refreshed["access"].(string)
	a.post("accounts/introspect/", object{"token": a.token})
	a.get("accounts/users/me/")
	a.call("PATCH", "accounts/users/me/", object{"desc": "test account"}, 200)
	a.get("policy/change-password-view/")
	for _, tc := range []struct {
		name string
		run  func(*apiSuite)
	}{
		{"policy", func(a *apiSuite) {
			policy := a.get("policy/policy/")
			a.call("PUT", "policy/policy/", policy, 200)
			a.call("PATCH", "policy/policy/", object{"expire_days": 0}, 200)
			if a.get("policy/policy/").(object)["expire_days"] != float64(0) {
				a.t.Error("explicit policy zero ignored")
			}
		}},
		{"site", func(a *apiSuite) {
			a.post("common/site-info/", object{"site_name": "integration"})
			a.post("common/theme/", object{"layout": "side"})
			a.post("common/theme/import/", a.get("common/theme/export/"))
		}},
		{"accounts", (*apiSuite).checkAccounts},
		{"time-filters", (*apiSuite).checkTimeFilters},
		{"config", (*apiSuite).checkConfig},
		{"files-monitor", (*apiSuite).checkResources},
		{"cluster", (*apiSuite).checkCluster},
		{"notifications", (*apiSuite).checkNotifications},
		{"jobs", (*apiSuite).checkJob},
		{"ws", (*apiSuite).checkWS},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sub := *a
			sub.t = t
			tc.run(&sub)
		})
	}
	audits := a.page("audit/?action=create")
	if len(audits) == 0 {
		t.Fatal("expected write audit")
	}
	a.get("audit/" + id(audits[0]) + "/")
	for _, path := range []string{
		"audit/?start=no", "audit/?start=2026-02-01T00:00:00Z&end=2026-01-01T00:00:00Z",
		"accounts/users/?online=wrong", "accounts/users/?last_login_before=no",
		"accounts/roles/?is_active=no", "accounts/roles/?is_system=no",
		"accounts/login-logs/?success=unknown", "notification/messages/?unread=no",
	} {
		a.call("GET", path, nil, 400)
	}
	// 使用独立测试用户完成改密；改密会使该用户的旧会话失效。
	rotateRole := a.create("accounts/roles/", object{"name": "rotate_role", "display_name": "测试用户"})
	other := a.create("accounts/users/", object{"username": "rotate", "password": a.password, "roles": []string{"rotate_role"}})
	login = challenge()
	login["username"] = "rotate"
	login["password"] = a.password
	admin := a.token
	a.token = a.post("accounts/login/", login).(object)["access"].(string)
	a.post("policy/change-password/", object{"old_password": a.password, "new_password": "New9!" + uuid.NewString()})
	a.token = admin
	a.remove("accounts/users/" + other + "/")
	a.remove("accounts/roles/" + rotateRole + "/")
	a.checkQueryBudget()
	a.post("accounts/logout/", object{"refresh": refreshed["refresh"]})
	a.covered()
}

func (a *apiSuite) checkTimeFilters() {
	stamp := time.Date(2026, 1, 2, 0, 15, 0, 0, time.Local)
	if err := a.db.Create(&model.AuditLog{Action: "update", ModelName: "TimeFilter", CreatedAt: stamp}).Error; err != nil {
		a.t.Fatal(err)
	}
	if err := a.db.Model(&model.User{}).Where("username = ?", "suite").Update("last_login", stamp).Error; err != nil {
		a.t.Fatal(err)
	}
	// 浏览器发送 UTC；在 UTC 环境也用另一时区验证相同的时间窗口。
	zone := time.UTC
	if _, offset := stamp.Zone(); offset == 0 {
		zone = time.FixedZone("UTC+8", 8*3600)
	}
	bound := func(delta time.Duration) string {
		return url.QueryEscape(stamp.Add(delta).In(zone).Format(time.RFC3339))
	}
	for _, query := range []string{
		"audit/?model=TimeFilter&start=" + bound(-time.Minute) + "&end=" + bound(time.Minute),
		"accounts/users/?last_login_after=" + bound(-time.Minute) + "&last_login_before=" + bound(time.Minute),
	} {
		if len(a.page(query)) != 1 {
			a.t.Errorf("missing record in time window: %s", query)
		}
	}
}

func (a *apiSuite) checkAccounts() {
	t := a.t
	m := object{"name": "测试菜单", "code": "example:entry", "path": "/demo", "menu_type": "menu", "is_visible": false, "is_active": false}
	menu := "menu/" + a.create("menu/", m) + "/"
	saved := a.get(menu).(object)
	if saved["is_visible"] != false || saved["is_active"] != false {
		t.Error("disabled/hidden menu changed on create")
	}
	a.post("menu/register/", m)
	a.call("PUT", menu, object{"name": "新名称", "is_active": true}, 200)
	a.call("PATCH", menu, object{"is_visible": true}, 200)
	a.get("menu/")
	a.get("menu/user_tree/")
	r := object{"name": "demo_role", "display_name": "测试角色", "is_active": false}
	role := "accounts/roles/" + a.create("accounts/roles/", r) + "/"
	if a.get(role).(object)["is_active"] != false {
		t.Error("disabled role changed on create")
	}
	a.call("PUT", role, object{"display_name": "新角色"}, 200)
	a.call("PATCH", role, object{"is_active": true}, 200)
	a.page("accounts/roles/?is_active=true")
	a.get("accounts/roles/all/")
	a.get("accounts/roles/menu_tree/")
	a.post("accounts/roles/accessible_menus/", object{"roles": []string{"demo_role"}})
	a.get("accounts/users/roles/")
	user := "accounts/users/" + a.create("accounts/users/", object{"username": "tester", "password": a.password, "is_active": false, "roles": []string{"demo_role"}}) + "/"
	if a.get(user).(object)["is_active"] != false {
		t.Error("disabled account changed on create")
	}
	a.call("PUT", user, object{"desc": "新描述"}, 200)
	a.call("PATCH", user, object{"is_active": true}, 200)
	if len(a.page("accounts/users/?search=tester&is_active=true")) != 1 {
		t.Error("user search did not match")
	}
	if err := a.db.Create(&model.UserLoginLog{Username: "suite", Success: false}).Error; err != nil {
		t.Fatal(err)
	}
	logs := a.page("accounts/login-logs/?username=suite&success=false")
	if len(logs) != 1 || logs[0].(object)["success"] != false {
		t.Error("failed login filter inaccurate")
	}
	a.post(user+"logout/", object{})
	a.remove(user)
	a.remove(role)
	a.remove(menu)
}

func (a *apiSuite) checkConfig() {
	config := "config/" + a.create("config/", object{"key": "test.key", "value": "first", "value_type": "string", "group": "demo"}) + "/"
	a.call("PUT", config, object{"value": "updated"}, 200)
	a.call("PATCH", config, object{"desc": "说明"}, 200)
	if a.get(config).(object)["value"] != "updated" {
		a.t.Error("partial update cleared config value")
	}
	a.page("config/?group=demo")
	a.get("config/groups/")
	a.get("config/by_group/?group=demo")
	a.get("config/get_value/?key=test.key")
	a.post("config/import/", a.get("config/export/"))
	a.remove(config)
}

func (a *apiSuite) checkCluster() {
	node := "cluster/nodes/" + a.create("cluster/nodes/", object{"name": "test-node", "host": "127.0.0.1", "port": 9000, "is_active": false}) + "/"
	if a.get(node).(object)["is_active"] != false {
		a.t.Error("disabled node changed on create")
	}
	a.call("PUT", node, object{"name": "updated"}, 200)
	a.call("PATCH", node, object{"port": 9001}, 200)
	a.page("cluster/nodes/")
	a.get("cluster/nodes/overview/")
	a.remove(node)
	root := "cluster/components/"
	info := object{"app_label": "integration", "name": "example", "version": "1.0"}
	component := root + id(a.post(root+"register/", info)) + "/"
	a.get(component)
	a.page(root)
	upgrade := object{"upgrade_version": "2.0", "upgrade_url": "https://example.invalid/release", "upgrade_checksum": strings.Repeat("a", 64)}
	a.post(component+"set_upgrade/", upgrade)
	if a.post(root+"heartbeat/", info).(object)["upgrade"] == nil {
		a.t.Error("upgrade not delivered")
	}
	a.post(component+"cancel_upgrade/", object{})
	a.post(component+"set_upgrade/", upgrade)
	a.post(component+"confirm_upgrade/", object{})
	a.post(component+"set_uninstall/", object{})
	if a.post(root+"heartbeat/", info).(object)["uninstall"] != true {
		a.t.Error("uninstall not delivered")
	}
	a.post(component+"cancel_uninstall/", object{})
	a.post(root+"unregister/", info)
	component = root + id(a.post(root+"register/", info)) + "/"
	a.remove(component)
}
