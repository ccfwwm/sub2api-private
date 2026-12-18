package servicebilling

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

type API struct {
	DB    *sql.DB
	cache *service.BillingCacheService
	auth  service.APIKeyAuthCacheInvalidator
}

func New(db *sql.DB, cache *service.BillingCacheService, auth service.APIKeyAuthCacheInvalidator) *API {
	return &API{db, cache, auth}
}

type call struct {
	*ledger
	c             *gin.Context
	svc           string
	admin         bool
	walletChanged bool
}
type endpoint func(*call) (any, error)

func (a *API) handle(role string, fn endpoint) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()
		tx, err := a.DB.BeginTx(ctx, nil)
		if err != nil {
			response.Error(c, 503, "BILLING_UNAVAILABLE")
			return
		}
		defer func() { _ = tx.Rollback() }()
		h := &call{ledger: &ledger{ctx: ctx, tx: tx, id: c.Param("id")}, c: c, admin: role == "admin"}
		switch role {
		case "service":
			raw := c.GetHeader("X-Service-Key")
			if len(raw) < 32 || h.row("SELECT id FROM billing_services WHERE enabled AND key_hash=$1", digest(raw)).Scan(&h.svc) != nil {
				response.Error(c, 403, errDenied.Error())
				return
			}
		case "user":
			u, ok := middleware.GetAuthSubjectFromContext(c)
			if !ok || u.UserID <= 0 {
				response.Error(c, 401, errDenied.Error())
				return
			}
			h.uid = u.UserID
		}
		out, err := fn(h)
		if err == nil {
			err = tx.Commit()
		}
		switch err {
		case nil:
			if h.uid > 0 && h.id != "" && c.Request.Method == "POST" && a.cache != nil && h.walletChanged {
				refresh, stop := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
				defer stop()
				_ = a.cache.InvalidateUserBalance(refresh, h.uid)
				if a.auth != nil {
					a.auth.InvalidateAuthCacheByUserID(refresh, h.uid)
				}
			}
			response.Success(c, out)
		case sql.ErrNoRows, errDenied:
			response.Error(c, 403, errDenied.Error())
		case errInvalid:
			response.Error(c, 400, errInvalid.Error())
		case errConflict:
			_ = tx.Rollback()
			if h.id != "" && h.uid > 0 {
				_, _ = a.DB.ExecContext(ctx, "INSERT INTO billing_anomalies(order_id,operation) SELECT id,$2 FROM billing_orders WHERE id=$1 AND user_id=$3", h.id, c.FullPath(), h.uid)
			}
			response.Error(c, 409, err.Error())
		case errDisabled:
			response.Error(c, 409, err.Error())
		case errOwing:
			response.Error(c, 402, err.Error())
		default:
			response.Error(c, 503, "BILLING_UNAVAILABLE")
		}
	}
}
func (a *API) User(g *gin.RouterGroup) {
	b := g.Group("/service-billing")
	b.GET("/products", a.handle("user", products))
	b.GET("/account", a.handle("user", account))
	b.PUT("/authorizations/:product", a.handle("user", authorize))
	b.POST("/grants", a.handle("user", grant))
	b.GET("/orders", a.handle("user", orders))
	b.GET("/orders/:id", a.handle("user", detail))
	b.GET("/transactions", a.handle("user", transactions))
}
func (a *API) Admin(g *gin.RouterGroup, step gin.HandlerFunc) {
	b := g.Group("/service-billing")
	b.GET("/products", a.handle("admin", products))
	b.GET("/services", a.handle("admin", services))
	b.PUT("/services/:id", step, a.handle("admin", register))
	b.PUT("/products/:id", step, a.handle("admin", configure))
	b.GET("/overview", a.handle("admin", overview))
	b.GET("/transactions", a.handle("admin", transactions))
	b.GET("/orders", a.handle("admin", orders))
	b.GET("/orders/:id", a.handle("admin", detail))
	b.POST("/orders/:id/adjustments", step, a.handle("admin", mutate("adjustments")))
}
func (a *API) Service(g *gin.RouterGroup) {
	b := g.Group("/service-billing")
	b.POST("/quotes", a.handle("service", quote))
	b.POST("/orders", a.handle("service", create))
	b.POST("/orders/:id/access", a.handle("service", access))
	for _, op := range []string{"snapshots", "reserve", "usage", "settle", "close", "adjustments"} {
		b.POST("/orders/:id/"+op, a.handle("service", mutate(op)))
	}
}
func mutate(op string) endpoint {
	return func(h *call) (any, error) {
		var c Command
		if h.c.ShouldBindJSON(&c) != nil {
			return nil, errInvalid
		}
		if err := h.load(h.svc); err != nil {
			return nil, err
		}
		if op == "adjustments" && !h.admin {
			var allowed bool
			if err := h.row("SELECT can_adjust FROM billing_services WHERE id=$1", h.svc).Scan(&allowed); err != nil || !allowed {
				return nil, errDenied
			}
		}
		h.walletChanged = h.live && (op == "adjustments" || op == "reserve" || op == "settle" || op == "close")
		return h.change(op, c)
	}
}
func (h *call) read(q string, args ...any) (any, error) {
	var raw json.RawMessage
	err := h.row(q, args...).Scan(&raw)
	return raw, err
}
func (h *call) offset() int {
	v, _ := strconv.Atoi(h.c.Query("offset"))
	if v < 0 || v > 10000000 {
		return 0
	}
	return v
}
func products(h *call) (any, error) {
	return h.read(`SELECT coalesce(json_agg(x),'[]') FROM (SELECT p.id,p.service_id,p.accepting,p.live,p.settlement_enabled,CASE WHEN $1 THEN p.pilot_user::text END AS pilot_user,v.* FROM billing_products p JOIN LATERAL
 (SELECT id AS version,mode,unit,meter,divisor,unit_price,multiplier,exchange_rate,minimum FROM billing_price_versions WHERE product=p.id ORDER BY id DESC LIMIT 1)v ON true
 WHERE (p.accepting AND (p.pilot_user IS NULL OR p.pilot_user=$2)) OR $1 ORDER BY p.id)x`, h.admin, h.uid)
}
func account(h *call) (any, error) {
	return h.read(`SELECT json_build_object('balance',balance,'frozen',frozen_balance,
 'outstanding',(SELECT coalesce(sum(r.outstanding),0) FROM billing_receivables r JOIN billing_orders o ON o.id=r.order_id WHERE o.user_id=u.id),
 'authorizations',(SELECT coalesce(json_agg(a),'[]') FROM billing_authorizations a WHERE a.user_id=u.id),
 'today',(SELECT coalesce(sum(t.amount) FILTER(WHERE t.kind IN ('charge','debt')),0)-coalesce(sum(t.amount) FILTER(WHERE t.kind='adjustment'),0)
 FROM billing_transactions t JOIN billing_orders o ON t.order_id=o.id WHERE o.user_id=u.id AND o.live AND t.created_at>=date_trunc('day',now(),'Asia/Shanghai')))
 FROM users u WHERE id=$1`, h.uid)
}
func authorize(h *call) (any, error) {
	var v struct {
		Enabled bool
		Order   string `json:"order_alert"`
		Daily   string `json:"daily_alert"`
		Low     bool   `json:"warn_low"`
		Limit   bool   `json:"warn_limit"`
		Summary bool   `json:"show_summary"`
	}
	v.Order = "50"
	v.Daily = "200"
	v.Low = true
	v.Limit = true
	v.Summary = true
	if h.c.ShouldBindJSON(&v) != nil || !money.MatchString(v.Order) || !money.MatchString(v.Daily) {
		return nil, errInvalid
	}
	var changed bool
	if err := h.row(`INSERT INTO billing_authorizations(user_id,product,enabled,order_alert,daily_alert,warn_low,warn_limit,show_summary)
 SELECT $1,id,$3,$4,$5,$6,$7,$8 FROM billing_products WHERE id=$2 ON CONFLICT(user_id,product) DO UPDATE SET
 enabled=$3,order_alert=$4,daily_alert=$5,warn_low=$6,warn_limit=$7,show_summary=$8,updated_at=now() RETURNING enabled`, h.uid, h.c.Param("product"), v.Enabled, v.Order, v.Daily, v.Low, v.Limit, v.Summary).Scan(&changed); err != nil {
		return nil, err
	}
	return account(h)
}
func grant(h *call) (any, error) {
	var v struct{ Product, Scope, Binding string }
	if h.c.ShouldBindJSON(&v) != nil || !identifier.MatchString(v.Binding) || (v.Scope != "start" && v.Scope != "read" && v.Scope != "control" && v.Scope != "quote") {
		return nil, errInvalid
	}
	var ok bool
	err := h.row(`SELECT $3<>'start' OR (p.accepting AND (p.pilot_user IS NULL OR p.pilot_user=$1) AND coalesce(a.enabled,false)) OR EXISTS (SELECT 1 FROM billing_orders WHERE product=$2 AND user_id=$1 AND request_id=$4) FROM billing_products p LEFT JOIN billing_authorizations a ON p.id=a.product AND a.user_id=$1 WHERE p.id=$2`, h.uid, v.Product, v.Scope, v.Binding).Scan(&ok)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errDenied
	}
	if err = h.exec("DELETE FROM billing_grants WHERE expires_at<now()"); err != nil {
		return nil, err
	}
	raw := token()
	return object{"grant": raw, "expires_in": 120}, h.exec("INSERT INTO billing_grants VALUES($1,$2,$3,$4,$5,now()+interval '120 seconds')", digest(raw), h.uid, v.Product, v.Scope, v.Binding)
}
func (h *call) identify(product, scope, binding string) error {
	raw := h.c.GetHeader("X-Service-Grant")
	if len(raw) != 64 {
		return errDenied
	}
	return h.row(`SELECT g.user_id FROM billing_grants g JOIN users u ON g.user_id=u.id JOIN billing_products p ON p.id=g.product
 WHERE g.digest=$1 AND g.product=$2 AND g.scope=$3 AND g.binding=$4 AND p.service_id=$5 AND g.expires_at>now() AND u.status='active' AND u.deleted_at IS NULL FOR UPDATE OF u`, digest(raw), product, scope, binding, h.svc).Scan(&h.uid)
}

type request struct {
	Product     string
	Request     string `json:"request_id"`
	Parent      string
	Fingerprint string
	Cost        string `json:"unit_cost"`
	Quantity    string
}

func (h *call) pricing(v request) (object, error) {
	var version int64
	var live, accept bool
	err := h.row(`SELECT v.id,v.unit_price,v.divisor,v.multiplier,v.exchange_rate,v.minimum,v.mode,v.meter,v.unit,p.live,p.accepting AND p.settlement_enabled AND (p.pilot_user IS NULL OR p.pilot_user=$3)
 FROM billing_products p JOIN billing_price_versions v ON p.id=v.product WHERE p.service_id=$1 AND p.id=$2 ORDER BY v.id DESC LIMIT 1 FOR SHARE OF p`, h.svc, v.Product, h.uid).Scan(&version, &h.base, &h.divisor, &h.multiplier, &h.exchange, &h.minimum, &h.mode, &h.meter, &h.unit, &live, &accept)
	if err != nil {
		return nil, err
	}
	if h.mode == "cost_plus" {
		h.base, err = amount(v.Cost)
		if err != nil || !h.base.IsPositive() {
			return nil, errInvalid
		}
	}
	q, err := amount(v.Quantity)
	if err != nil || !q.IsPositive() {
		return nil, errInvalid
	}
	rate := h.base.Mul(h.multiplier).Mul(h.exchange).Round(8)
	estimate, err := price(h.mode, rate, h.divisor, h.minimum, q)
	if err != nil {
		return nil, err
	}
	return object{"version": version, "unit": h.unit, "meter": h.meter, "rate": rate, "divisor": h.divisor, "estimated": estimate, "live": live, "accepting": accept}, nil
}
func quote(h *call) (any, error) {
	var v request
	if h.c.ShouldBindJSON(&v) != nil {
		return nil, errInvalid
	}
	if err := h.identify(v.Product, "quote", v.Request); err != nil {
		return nil, err
	}
	out, err := h.pricing(v)
	if err != nil {
		return nil, err
	}
	out["account"], err = h.read(`SELECT json_build_object('balance',balance,'outstanding',(SELECT coalesce(sum(r.outstanding),0) FROM billing_receivables r JOIN billing_orders o ON o.id=r.order_id WHERE o.user_id=u.id),
 'authorizations',(SELECT coalesce(json_agg(a),'[]') FROM (SELECT product,enabled,order_alert,daily_alert,warn_low,warn_limit FROM billing_authorizations WHERE user_id=u.id AND product=$2)a),
 'today',(SELECT coalesce(sum(CASE WHEN t.kind IN ('charge','debt') THEN t.amount WHEN t.kind='adjustment' THEN -t.amount ELSE 0 END),0)
 FROM billing_transactions t JOIN billing_orders o ON t.order_id=o.id WHERE o.user_id=u.id AND o.product=$2 AND o.live AND t.created_at>=date_trunc('day',now(),'Asia/Shanghai')))
 FROM users u WHERE id=$1`, h.uid, v.Product)
	return out, err
}
func create(h *call) (any, error) {
	var v request
	if h.c.ShouldBindJSON(&v) != nil || !identifier.MatchString(v.Request) || !identifier.MatchString(v.Fingerprint) {
		return nil, errInvalid
	}
	if err := h.identify(v.Product, "start", v.Request); err != nil {
		return nil, err
	}
	if v.Parent != "" {
		var parent string
		if err := h.row("SELECT id FROM billing_orders WHERE id=$1 AND product=$2 AND user_id=$3", v.Parent, v.Product, h.uid).Scan(&parent); err != nil {
			return nil, errDenied
		}
	}
	var fp string
	err := h.row("SELECT id,fingerprint FROM billing_orders WHERE user_id=$1 AND product=$2 AND request_id=$3", h.uid, v.Product, v.Request).Scan(&h.id, &fp)
	if err == nil {
		if fp != v.Fingerprint {
			return nil, errConflict
		}
		return detail(h)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	out, err := h.pricing(v)
	if err != nil {
		return nil, err
	}
	if out["accepting"] != true {
		return nil, errDisabled
	}
	var ok, debt bool
	if err = h.row(`SELECT enabled,EXISTS(SELECT 1 FROM billing_receivables r JOIN billing_orders o ON o.id=r.order_id WHERE o.user_id=$1 AND r.outstanding>0)
 FROM billing_authorizations WHERE user_id=$1 AND product=$2 FOR SHARE`, h.uid, v.Product).Scan(&ok, &debt); err != nil {
		return nil, err
	}
	if !ok {
		return nil, errDenied
	}
	if debt {
		return nil, errOwing
	}
	h.id = token()
	if err = h.exec(`INSERT INTO billing_orders(id,user_id,product,request_id,fingerprint,version_id,live,estimated,parent_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,nullif($9,''))`, h.id, h.uid, v.Product, v.Request, v.Fingerprint, out["version"], out["live"], out["estimated"], v.Parent); err != nil {
		return nil, err
	}
	return detail(h)
}
func access(h *call) (any, error) {
	var v struct{ Product, Scope string }
	if h.c.ShouldBindJSON(&v) != nil || (v.Scope != "read" && v.Scope != "control") {
		return nil, errInvalid
	}
	if err := h.identify(v.Product, v.Scope, h.id); err != nil {
		return nil, err
	}
	var ok bool
	if err := h.row("SELECT product=$1 FROM billing_orders WHERE id=$2 AND user_id=$3", v.Product, h.id, h.uid).Scan(&ok); err != nil || !ok {
		return nil, errDenied
	}
	return detail(h)
}
