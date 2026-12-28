package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"adminx/internal/model"
	"github.com/gorilla/websocket"
)

func (a *apiSuite) checkResources() {
	content := "temporary file for route test"
	record := "files/records/" + a.create("files/upload/", []byte(content)) + "/"
	if len(a.page("files/records/")) != 1 || a.get(record+"download/") != content {
		a.t.Fatal("file content mismatch")
	}
	a.remove(record)
	if len(a.page("files/records/")) != 0 {
		a.t.Error("deleted file still listed")
	}
	for _, path := range []string{"monitor/resources/", "monitor/resources/history/?range=1h&interval=5m", "monitor/netstat/", "common/components/", "common/dashboard/stats/"} {
		a.get(path)
	}
}

// 外发只到内存替身，不访问用户网络、DNS 或业务服务。
type localDelivery struct{}

func (localDelivery) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != "POST" || r.URL.Host != "notify.invalid" {
		return nil, fmt.Errorf("unexpected outbound request")
	}
	return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok")), Header: make(http.Header)}, nil
}

func (a *apiSuite) checkNotifications() {
	n := model.Notification{Title: "integration", Content: "sample"}
	if err := a.db.Create(&n).Error; err != nil {
		a.t.Fatal(err)
	}
	root := "notification/messages/"
	a.get(root + "unread_count/")
	if len(a.page(root+"?unread=true")) == 0 {
		a.t.Error("unread notification missing")
	}
	a.post(root+n.ID+"/mark_read/", object{})
	a.post(root+"mark_all_read/", object{})
	if len(a.page(root+"?unread=true")) != 0 {
		a.t.Error("read notification still unread")
	}
	prev := http.DefaultTransport
	http.DefaultTransport = localDelivery{}
	defer func() { http.DefaultTransport = prev }()
	hook := object{"name": "test", "url": "https://notify.invalid/test", "events": "info", "is_active": false}
	a.call("POST", "notification/webhooks/", object{"url": hook["url"]}, 400)
	k := a.create("notification/webhooks/", hook)
	path := "notification/webhooks/" + k + "/"
	rows := a.page("notification/webhooks/")
	if len(rows) != 1 || rows[0].(object)["is_active"] != false {
		a.t.Error("disabled webhook changed on create")
	}
	hook["is_active"] = true
	a.call("PUT", path, hook, 200)
	patched := a.call("PATCH", path, object{"name": "changed"}, 200).(object)
	if patched["name"] != "changed" || patched["url"] != hook["url"] || patched["is_active"] != true {
		a.t.Error("updating the webhook name changed other properties")
	}
	a.post(path+"test/", object{})
	if len(a.page("notification/webhook-logs/?webhook_id="+k)) != 1 {
		a.t.Error("test delivery log missing")
	}
	a.remove(path)
}

func (a *apiSuite) checkJob() {
	j := object{"name": "sample", "command_type": "python", "handler": "jobs.SampleTask", "trigger_type": "interval", "trigger_config": `{"minutes":5}`, "is_active": false}
	k := a.create("jobs/", j)
	path := "jobs/" + k + "/"
	if a.get(path).(object)["is_active"] != false {
		a.t.Error("disabled job changed on create")
	}
	a.call("PUT", path, j, 200)
	a.call("PATCH", path, object{"is_active": true}, 200)
	a.get("jobs/status/")
	a.page("jobs/")
	a.post("jobs/reload/", object{})
	a.post(path+"run_once/", object{})
	deadline := time.Now().Add(3 * time.Second)
	for {
		logs := a.page("jobs/logs/?job_id=" + k)
		if len(logs) == 1 && logs[0].(object)["status"] == "success" {
			break
		}
		if time.Now().After(deadline) {
			a.t.Fatal("sample handler did not complete")
		}
		time.Sleep(20 * time.Millisecond)
	}
	a.remove(path)
}

func (a *apiSuite) checkWS() {
	s := httptest.NewServer(a.engine)
	defer s.Close()
	const path = "/adminx/ws/log/"
	d := websocket.Dialer{Subprotocols: []string{a.token}, HandshakeTimeout: 3 * time.Second}
	conn, res, err := d.Dial("ws"+strings.TrimPrefix(s.URL, "http")+path, nil)
	if err != nil {
		a.t.Fatal(err)
	}
	defer conn.Close()
	if res.StatusCode != 101 {
		a.t.Fatal("WS upgrade failed")
	}
	a.mark("GET", path)
	a.t.Logf("PASS GET %s 101", path)
}
