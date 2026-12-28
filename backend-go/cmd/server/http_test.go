package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"adminx/internal/config"
	"adminx/internal/database"
	"adminx/internal/model"
	"adminx/pkg/crypto"
	"adminx/pkg/response"
)

const base = "/adminx/api/v1/"

type object = map[string]any

type apiSuite struct {
	t                          *testing.T
	db                         *gorm.DB
	engine                     *gin.Engine
	token, component, password string
	routes                     map[string]bool
	meter                      *queryMeter
}

// 只在本进程创建测试用户、数据库和临时目录；不读取任何环境配置。
func newAPI(t *testing.T) *apiSuite {
	t.Helper()
	t.Chdir(t.TempDir())
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := &config.Config{
		Server:   config.ServerConfig{Mode: gin.TestMode, BasePath: "/adminx"},
		Database: config.DBConfig{Driver: config.DriverSQLite, DSN: ":memory:", LogLevel: "silent"},
		JWT:      config.JWTConfig{Secret: uuid.NewString(), Issuer: "suite", AccessExpire: "30m", RefreshExpire: "168h"},
		Security: config.SecurityConfig{ComponentSecret: uuid.NewString()},
	}
	db, err := database.Init(cfg, log)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	password := "Ax!9" + uuid.NewString()
	hash, err := crypto.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	user := model.User{Username: "suite", Password: hash, IsSuperuser: true, IsActive: true}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	meter := &queryMeter{Interface: db.Logger}
	db.Logger = meter
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	engine, stop := buildApp(ctx, cfg, db, nil, log, false)
	t.Cleanup(stop)
	a := &apiSuite{
		t: t, db: db, engine: engine, meter: meter,
		component: cfg.Security.ComponentSecret, password: password, routes: map[string]bool{},
	}
	for _, route := range engine.Routes() {
		a.routes[route.Method+" "+route.Path] = false
	}
	return a
}

func (a *apiSuite) mark(method, path string) {
	a.t.Helper()
	key := method + " " + path
	if _, ok := a.routes[key]; !ok {
		a.t.Fatalf("unregistered test route: %s", key)
	}
	a.routes[key] = true
}

func (a *apiSuite) covered() {
	var missing []string
	for key, ok := range a.routes {
		if !ok {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)
	if len(missing) != 0 {
		a.t.Errorf("routes without passing cases: %v", missing)
	}
	a.t.Logf("verified %d/%d registered routes", len(a.routes)-len(missing), len(a.routes))
}

func (a *apiSuite) call(method, path string, body any, code int) any {
	a.t.Helper()
	ct := "application/json"
	var buf bytes.Buffer
	if file, ok := body.([]byte); ok {
		form := multipart.NewWriter(&buf)
		part, err := form.CreateFormFile("file", "example.txt")
		if err != nil {
			a.t.Fatal(err)
		}
		if _, err = part.Write(file); err != nil {
			a.t.Fatal(err)
		}
		if err = form.Close(); err != nil {
			a.t.Fatal(err)
		}
		ct = form.FormDataContentType()
	} else if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			a.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, base+path, &buf)
	req.Header.Set("Content-Type", ct)
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	if strings.HasPrefix(path, "cluster/components/") {
		req.Header.Set("X-Component-Token", a.component)
	}
	w := httptest.NewRecorder()
	c := gin.CreateTestContextOnly(w, a.engine)
	c.Request = req
	a.engine.HandleContext(c)
	if w.Code != 200 || w.Header().Get("X-Request-ID") == "" || w.Header().Get("Cache-Control") == "" {
		a.t.Fatalf("%s %s: HTTP %d, missing common headers or transport failure", method, path, w.Code)
	}
	var result any
	if strings.HasSuffix(path, "/download/") && code == 200 {
		result = w.Body.String()
	} else {
		var out struct {
			Code int    `json:"code"`
			Msg  string `json:"msg"`
			Data any    `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			a.t.Fatalf("%s %s: malformed response: %v", method, path, err)
		}
		if response.Code(c) != out.Code {
			a.t.Fatalf("%s %s: logged result does not match body", method, path)
		}
		if out.Code != code {
			a.t.Fatalf("%s %s: want %d, got %d (%s)", method, path, code, out.Code, out.Msg)
		}
		result = out.Data
	}
	if code >= 200 && code < 300 {
		// 只记录 Gin 实际匹配的模板，不从测试请求自行推断。
		key := c.FullPath()
		a.mark(method, key)
		a.t.Logf("PASS %s %s %d", method, key, code)
	}
	return result
}
func (a *apiSuite) get(path string) any { a.t.Helper(); return a.call("GET", path, nil, 200) }
func (a *apiSuite) post(path string, body any) any {
	a.t.Helper()
	return a.call("POST", path, body, 200)
}
func (a *apiSuite) create(path string, body any) string {
	a.t.Helper()
	return id(a.call("POST", path, body, 201))
}
func (a *apiSuite) remove(path string) { a.t.Helper(); a.call("DELETE", path, nil, 204) }
func (a *apiSuite) page(path string) []any {
	a.t.Helper()
	page := a.get(path).(object)
	items, ok := page["results"].([]any)
	if !ok || page["count"].(float64) < float64(len(items)) {
		a.t.Fatalf("%s: malformed page", path)
	}
	return items
}
func id(value any) string { return fmt.Sprint(value.(object)["id"]) }
