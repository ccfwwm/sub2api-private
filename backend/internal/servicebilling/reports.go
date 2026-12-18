package servicebilling

import (
	"encoding/hex"
	"strconv"
)

func services(h *call) (any, error) {
	return h.read(`SELECT coalesce(json_agg(x),'[]') FROM (SELECT id,enabled,can_adjust,key_hash IS NOT NULL AS configured FROM billing_services ORDER BY id)x`)
}
func register(h *call) (any, error) {
	var v struct {
		Enabled   bool
		CanAdjust bool   `json:"can_adjust"`
		Hash      string `json:"key_hash"`
	}
	if h.c.ShouldBindJSON(&v) != nil || !identifier.MatchString(h.id) {
		return nil, errInvalid
	}
	if v.Hash != "" {
		b, err := hex.DecodeString(v.Hash)
		if err != nil || len(b) != 32 {
			return nil, errInvalid
		}
		v.Hash = hex.EncodeToString(b)
	}
	err := h.exec(`INSERT INTO billing_services(id,enabled,key_hash,can_adjust) VALUES($1,$2,nullif($3,''),$4)
 ON CONFLICT(id) DO UPDATE SET enabled=$2,can_adjust=$4,key_hash=coalesce(excluded.key_hash,billing_services.key_hash)`, h.id, v.Enabled, v.Hash, v.CanAdjust)
	return object{"id": h.id}, err
}
func configure(h *call) (any, error) {
	var v struct {
		Service                                         string `json:"service_id"`
		Pilot                                           string `json:"pilot_user"`
		Accepting, Live                                 bool
		Settle                                          bool `json:"settlement_enabled"`
		Mode, Unit, Meter, Divisor, Minimum, Multiplier string
		Base                                            string `json:"unit_price"`
		Exchange                                        string `json:"exchange_rate"`
	}
	v.Settle = true
	if h.c.ShouldBindJSON(&v) != nil || !identifier.MatchString(h.id) || !identifier.MatchString(v.Unit) || !identifier.MatchString(v.Meter) {
		return nil, errInvalid
	}
	switch v.Mode {
	case "fixed", "duration", "count", "quantity", "cost_plus":
	default:
		return nil, errInvalid
	}
	for _, s := range []string{v.Exchange, v.Base, v.Divisor, v.Multiplier, v.Minimum} {
		if !money.MatchString(s) {
			return nil, errInvalid
		}
	}
	for _, s := range []string{v.Exchange, v.Divisor, v.Multiplier} {
		x, _ := amount(s)
		if !x.IsPositive() {
			return nil, errInvalid
		}
	}
	base, _ := amount(v.Base)
	if v.Mode != "cost_plus" && !base.IsPositive() {
		return nil, errInvalid
	}
	if v.Pilot != "" {
		id, err := strconv.ParseInt(v.Pilot, 10, 64)
		if err != nil || id < 1 {
			return nil, errInvalid
		}
	}
	var product string
	err := h.row(`INSERT INTO billing_products(id,service_id,accepting,live,settlement_enabled,pilot_user) VALUES($1,$2,$3,$4,$5,NULLIF($6,'')::bigint)
 ON CONFLICT(id) DO UPDATE SET accepting=$3,live=$4,settlement_enabled=$5,pilot_user=excluded.pilot_user WHERE billing_products.service_id=$2 RETURNING id`, h.id, v.Service, v.Accepting, v.Live, v.Settle, v.Pilot).Scan(&product)
	if err != nil {
		return nil, err
	}
	var version int64
	err = h.row(`INSERT INTO billing_price_versions(product,mode,unit,meter,divisor,unit_price,multiplier,exchange_rate,minimum)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`, product, v.Mode, v.Unit, v.Meter, v.Divisor, v.Base, v.Multiplier, v.Exchange, v.Minimum).Scan(&version)
	return object{"id": product, "version": version}, err
}
func orders(h *call) (any, error) {
	return h.read(`SELECT coalesce(json_agg(x),'[]') FROM (SELECT o.id,o.user_id,o.request_id,o.product,o.live,o.created_at,o.state,o.held,o.amount,o.paid,coalesce(r.outstanding,0) outstanding
 FROM billing_orders o LEFT JOIN billing_receivables r ON r.order_id=o.id
 WHERE ($1 OR o.user_id=$2) AND (NOT $3 OR r.outstanding>0) ORDER BY o.created_at DESC,o.id LIMIT 50 OFFSET $4)x`, h.admin, h.uid, h.c.Query("debt") == "true", h.offset())
}
func transactions(h *call) (any, error) {
	return h.read(`SELECT coalesce(json_agg(x),'[]') FROM (SELECT t.*,o.product,o.live FROM billing_transactions t JOIN billing_orders o ON o.id=t.order_id
 WHERE ($1 OR o.user_id=$2) AND ($3='' OR t.order_id=$3) ORDER BY t.id DESC LIMIT 100 OFFSET $4)x`, h.admin, h.uid, h.c.Query("order_id"), h.offset())
}
func detail(h *call) (any, error) {
	return h.read(`SELECT json_build_object('order_id',o.id,'parent',o.parent_id,'owner',o.user_id,'product',o.product,'live',o.live,'state',o.state,'held',o.held,
 'amount',o.amount,'paid',o.paid,'estimated',o.estimated,'outstanding',coalesce(r.outstanding,0),'balance',u.balance,'version',o.version_id,
 'order_alert',a.order_alert,'daily_alert',a.daily_alert,'warn_low',a.warn_low,'warn_limit',a.warn_limit,'show_summary',a.show_summary,
 'today',(SELECT coalesce(sum(CASE WHEN t.kind IN ('charge','debt') THEN t.amount WHEN t.kind='adjustment' THEN -t.amount ELSE 0 END),0)
 FROM billing_transactions t JOIN billing_orders oo ON t.order_id=oo.id WHERE oo.user_id=u.id AND oo.product=o.product AND oo.live AND t.created_at>=date_trunc('day',now(),'Asia/Shanghai')),
 'rate',(SELECT rate FROM billing_price_snapshots WHERE order_id=o.id ORDER BY created_at DESC LIMIT 1),'prices',(SELECT coalesce(json_agg(s),'[]') FROM (SELECT id,rate,created_at FROM billing_price_snapshots WHERE order_id=o.id ORDER BY created_at DESC LIMIT 100)s),
 'items',(SELECT coalesce(json_agg(i),'[]') FROM (SELECT event_id,item_id,attempt_id,quantity,outcome,amount,settled_at,settlement_ref,snapshot_id FROM billing_usage_events
 WHERE order_id=o.id ORDER BY created_at DESC,event_id LIMIT 100 OFFSET $4)i))
 FROM billing_orders o JOIN users u ON u.id=o.user_id LEFT JOIN billing_authorizations a ON a.product=o.product AND a.user_id=o.user_id
 LEFT JOIN billing_receivables r ON r.order_id=o.id WHERE o.id=$1 AND ($2 OR o.user_id=$3)`, h.id, h.admin, h.uid, h.offset())
}
func overview(h *call) (any, error) {
	return h.read(`SELECT json_build_object('orders',count(*),'revenue',coalesce(sum(o.paid),0),'held',coalesce(sum(o.held),0),
 'outstanding',coalesce(sum(r.outstanding),0),'remaining',coalesce(sum(greatest(o.estimated-o.amount,0)) FILTER(WHERE o.state='open'),0),
 'conflicts',(SELECT count(*) FROM billing_anomalies WHERE created_at>=now()-interval '24 hours'),'mismatches',count(*) FILTER(WHERE o.amount<>o.paid+coalesce(r.outstanding,0) OR o.state='closed' AND o.held<>0),
 'stale',count(*) FILTER(WHERE o.state='open' AND o.updated_at<now()-interval '10 minutes'),
 'unsettled',(SELECT coalesce(sum(e.amount),0) FROM billing_usage_events e JOIN billing_orders x ON x.id=e.order_id WHERE x.live AND e.settled_at IS NULL))
 FROM billing_orders o LEFT JOIN billing_receivables r ON r.order_id=o.id WHERE o.live`)
}
