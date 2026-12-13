package servicebilling

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/shopspring/decimal"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync"
	"testing"
)

func TestPrice(t *testing.T) {
	for _, v := range []struct{ mode, qty, rate, div, want string }{
		{"cost_plus", "60", "4.62", "3600", "0.077"}, {"duration", "3600", "4.62", "3600", "4.62"}, {"count", "3", "0.02", "1", "0.06"}, {"quantity", "1.5", "2", "1", "3"}, {"fixed", "1", "3.5", "1", "3.5"}} {
		d := decimal.RequireFromString
		got, e := price(v.mode, d(v.rate), d(v.div), decimal.Zero, d(v.qty))
		if e != nil || got.String() != v.want {
			t.Fatal(got, e)
		}
	}
}
func TestExternalBilling(t *testing.T) {
	dsn := os.Getenv("BILLING_TEST_POSTGRES")
	if dsn == "" {
		t.Skip("set BILLING_TEST_POSTGRES to run isolated integration test")
	}
	db, e := sql.Open("postgres", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = db.Close() }()
	schema := "billing_" + token()[:12]
	if _, e = db.Exec("CREATE SCHEMA " + schema); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if _, err := db.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	sandbox, e := sql.Open("postgres", dsn+" search_path="+schema)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = sandbox.Close() }()
	sqlRun := func(q string, args ...any) {
		t.Helper()
		if _, err := sandbox.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	sqlRun(`CREATE TABLE users(id bigint primary key, balance numeric(20,8),frozen_balance numeric(20,8) default 0,total_recharged numeric(20,8) default 0,status text default 'active', updated_at timestamptz,deleted_at timestamptz); INSERT INTO users(id,balance) VALUES(1,10),(2,10)`)
	migration, e := os.ReadFile("../../migrations/267_service_billing.sql")
	if e != nil {
		t.Fatal(e)
	}
	sqlRun(string(migration))
	key := token()
	api := New(sandbox, nil, nil)
	g := gin.New()
	api.Service(g.Group(""))
	api.User(g.Group("", func(c *gin.Context) {
		id := int64(1)
		if c.GetHeader("test-owner") == "other" {
			id = 2
		}
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: id})
	}))
	api.Admin(g.Group("/admin"), func(c *gin.Context) { c.Next() })
	run := func(method, path string, v object, grant string, want int) object {
		t.Helper()
		b, _ := json.Marshal(v)
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, path, bytes.NewReader(b))
		r.Header.Set("X-Service-Key", key)
		r.Header.Set("X-Service-Grant", grant)
		r.Header.Set("test-owner", grant)
		g.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s %s %d want %d %s", method, path, w.Code, want, w.Body.String())
			return object{}
		}
		var reply struct{ Data object }
		_ = json.Unmarshal(w.Body.Bytes(), &reply)
		return reply.Data
	}
	root := "/service-billing"
	admin := "/admin" + root
	run("PUT", admin+"/services/zerowall", object{"key_hash": digest(key), "enabled": true}, "", 200)
	cfg := object{"service_id": "zerowall", "accepting": true, "mode": "cost_plus", "unit": "second", "meter": "compute_time", "divisor": "3600", "unit_price": "0", "minimum": "0", "exchange_rate": "1", "multiplier": "1.5"}
	update := func() { run("PUT", admin+"/products/cellgemma", cfg, "", 200) }
	update()
	grant := func(id, scope string) string {
		g := run("POST", root+"/grants", object{"product": "cellgemma", "scope": scope, "binding": id}, "", 200)
		return fmt.Sprint(g["grant"])
	}
	run("POST", root+"/grants", object{"product": "cellgemma", "scope": "start", "binding": "a"}, "", 403)
	run("PUT", root+"/authorizations/cellgemma", object{"enabled": true}, "", 200)
	createOrder := func(id string, want int) string {
		req := object{"request_id": id, "product": "cellgemma", "fingerprint": id, "unit_cost": "3.08", "quantity": "3600"}
		run("POST", root+"/quotes", req, grant(id, "quote"), 200)
		res := run("POST", root+"/orders", req, grant(id, "start"), want)
		return root + "/orders/" + fmt.Sprint(res["order_id"])
	}
	check := func(balance, owed float64) {
		a := run("GET", root+"/account", nil, "", 200)
		if a["balance"] != balance || a["outstanding"] != owed || a["frozen"] != float64(0) {
			t.Errorf("account %v", a)
		}
	}
	exercise := func(id string, live bool) {
		path := createOrder(id, 200)
		if path != createOrder(id, 200) {
			t.Fatal("duplicate order")
		}
		run("GET", path, nil, "other", 403)
		if live {
			cfg["multiplier"] = "2"
			update()
		}
		p := run("POST", path+"/snapshots", object{"request_id": "s", "source_ref": "gpu1", "unit_cost": "3.08"}, "", 200)
		if p["rate"] != "4.62" {
			t.Fatal(p)
		}
		item := func(i int, q string) object {
			return object{"event_id": fmt.Sprint(i), "attempt_id": "1", "item_id": fmt.Sprint(i), "pricing_snapshot_id": p["pricing_snapshot_id"], "quantity": q, "unit": "second", "meter": "compute_time", "outcome": "completed"}
		}
		body := object{"events": []object{item(1, "60"), item(2, "60")}, "request_id": "e"}
		run("POST", path+"/reserve", body, "", 200)
		var wg sync.WaitGroup
		for i := 0; i < 100; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); run("POST", path+"/usage", body, "", 200) }()
		}
		wg.Wait()
		run("POST", path+"/usage", object{"events": []object{item(1, "65")}, "request_id": "other"}, "", 409)
		s := run("POST", path+"/settle", object{"request_id": "t"}, "", 200)
		if s["amount"] != "0.154" {
			t.Fatal(s)
		}
		failed := item(3, "60")
		failed["outcome"] = "failed"
		run("POST", path+"/usage", object{"request_id": "e2", "events": []object{failed, item(4, "10800")}}, "", 200)
		run("POST", path+"/close", object{"request_id": "done"}, "", 200)
		if !live {
			check(10, 0)
			return
		}
		check(0, 4.014)
		createOrder("unpaid", 402)
		sqlRun("UPDATE users SET balance=balance+20,total_recharged=total_recharged+20 WHERE id=1")
		check(15.986, 0)
		run("POST", path+"/adjustments", object{"request_id": "denied", "amount": "1", "reason": "test"}, "", 403)
		run("POST", "/admin"+path+"/adjustments", object{"request_id": "refund", "amount": "1", "reason": "test"}, "", 200)
		check(16.986, 0)
		path = createOrder("new", 200)
		if run("POST", path+"/snapshots", object{"request_id": "s", "source_ref": "gpu1", "unit_cost": "3.08"}, "", 200)["rate"] != "6.16" {
			t.Fatal("new version")
		}
		run("GET", admin+"/overview", nil, "", 200)
	}
	exercise("sim", false)
	cfg["live"] = true
	update()
	if dir := os.Getenv("BILLING_TEST_NODE_DIR"); dir != "" {
		srv := httptest.NewServer(g)
		defer srv.Close()
		cmd := exec.Command("node", "--test", "--import", "tsx", "tests/cellgemma-orders.test.ts")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "TEST_LEDGER="+srv.URL+root, "TEST_KEY="+key)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Node ledger integration: %s", out)
		} else {
			t.Log(string(out))
		}
		check(9.846, 0)
		sqlRun("UPDATE users SET balance=10 WHERE id=1")
	}
	exercise("real", true)
	run("PUT", root+"/authorizations/cellgemma", object{"enabled": true}, "other", 200)
	cfg["pilot_user"] = "2"
	update()
	run("POST", root+"/grants", object{"product": "cellgemma", "scope": "start", "binding": "excluded"}, "", 403)
	run("GET", root+"/products", nil, "", 200)
	run("GET", admin+"/products", nil, "", 200)
	other := run("POST", root+"/grants", object{"product": "cellgemma", "scope": "start", "binding": "retry"}, "other", 200)
	parent := root + "/orders/" + fmt.Sprint(run("POST", root+"/orders", object{"product": "cellgemma", "request_id": "real", "fingerprint": "real", "unit_cost": "3.08", "quantity": "3600"}, grant("real", "start"), 200)["order_id"])
	run("POST", root+"/orders", object{"parent": parent[len(root+"/orders/"):], "request_id": "retry", "product": "cellgemma", "quantity": "60", "fingerprint": "a", "unit_cost": "3.08"}, fmt.Sprint(other["grant"]), 403)
	run("PUT", admin+"/products/pages", object{"service_id": "zerowall", "accepting": true, "mode": "count", "unit": "page", "meter": "print", "divisor": "1", "unit_price": "0.03", "minimum": "0", "exchange_rate": "1", "multiplier": "1"}, "", 200)
	run("PUT", root+"/authorizations/pages", object{"enabled": true}, "", 200)
	g2 := run("POST", root+"/grants", object{"product": "pages", "scope": "start", "binding": "print1"}, "", 200)
	printOrder := run("POST", root+"/orders", object{"product": "pages", "request_id": "print1", "quantity": "2", "fingerprint": "abc"}, fmt.Sprint(g2["grant"]), 200)
	path := root + "/orders/" + fmt.Sprint(printOrder["order_id"])
	snap := run("POST", path+"/snapshots", object{"request_id": "s1", "source_ref": "printer"}, "", 200)
	run("POST", path+"/usage", object{"request_id": "first", "events": []object{{"item_id": "i", "event_id": "e", "attempt_id": "a", "pricing_snapshot_id": snap["pricing_snapshot_id"], "meter": "print", "unit": "page", "quantity": "2", "outcome": "completed"}}}, "", 200)
	if result := run("POST", path+"/close", object{"request_id": "finish"}, "", 200); result["amount"] != "0.06" {
		t.Fatal(result)
	}
	check(16.986, 0)
}
