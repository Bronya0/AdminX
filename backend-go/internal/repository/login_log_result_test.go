package repository

import (
	"log/slog"
	"testing"

	"adminx/internal/config"
	"adminx/internal/database"
	"adminx/internal/model"
)

func TestLoginLogPreservesFailureAndStableOrder(t *testing.T) {
	db, err := database.Init(&config.Config{Database: config.DBConfig{Driver: config.DriverSQLite, DSN: ":memory:"}}, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	r := NewLoginLogRepo(db)
	first := &model.UserLoginLog{Username: "tester", Success: false}
	if err := r.Create(first); err != nil {
		t.Fatal(err)
	}
	if err := r.Create(&model.UserLoginLog{Username: "tester", Success: true, CreatedAt: first.CreatedAt}); err != nil {
		t.Fatal(err)
	}
	failed := false
	logs, count, err := r.List(0, 10, "tester", "", &failed)
	if err != nil || count != 1 || len(logs) != 1 || logs[0].Success {
		t.Fatalf("want one failed login; got count=%d, err=%v", count, err)
	}
	var last string
	for i := 0; i < 2; i++ {
		rows, n, err := r.List(i, 1, "tester", "", nil)
		if err != nil || n != 2 || len(rows) != 1 || (i > 0 && rows[0].ID >= last) {
			t.Fatalf("unstable page %d", i+1)
		}
		last = rows[0].ID
	}
}
