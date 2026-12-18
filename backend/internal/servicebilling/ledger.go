// Package servicebilling settles external usage separately from model API keys.
package servicebilling

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"

	"github.com/shopspring/decimal"
)

type D = decimal.Decimal
type object = map[string]any

var (
	errInvalid  = errors.New("INVALID_BILLING_REQUEST")
	errDenied   = errors.New("SERVICE_ACCESS_DENIED")
	errConflict = errors.New("BILLING_CONFLICT")
	errOwing    = errors.New("PAYMENT_REQUIRED")
	errDisabled = errors.New("BILLING_DISABLED")
	identifier  = regexp.MustCompile("^[a-zA-Z0-9_.:-]{1,128}$")
	money       = regexp.MustCompile("^[0-9]{1,12}([.][0-9]{1,8})?$")
)

func token() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func digest(s string) string   { hash := sha256.Sum256([]byte(s)); return hex.EncodeToString(hash[:]) }
func fingerprint(v any) string { b, _ := json.Marshal(v); return digest(string(b)) }
func amount(s string) (D, error) {
	if !money.MatchString(s) {
		return D{}, errInvalid
	}
	return decimal.NewFromString(s)
}
func min(a, b D) D {
	if a.LessThan(b) {
		return a
	}
	return b
}
func positive(x D) D {
	if x.IsNegative() {
		return decimal.Zero
	}
	return x
}
func price(mode string, rate, divisor, minimum, qty D) (D, error) {
	if !rate.IsPositive() || !divisor.IsPositive() || qty.IsNegative() {
		return D{}, errInvalid
	}
	if (mode == "fixed" && !qty.Equal(decimal.NewFromInt(1))) || (mode == "count" && !qty.Equal(qty.Truncate(0))) {
		return D{}, errInvalid
	}
	if qty.IsZero() {
		return decimal.Zero, nil
	}
	v := rate.Mul(qty).DivRound(divisor, 8)
	if v.LessThan(minimum) {
		return minimum, nil
	}
	return v, nil
}

type Event struct {
	ID       string `json:"event_id"`
	Item     string `json:"item_id"`
	Attempt  string `json:"attempt_id"`
	Snapshot string `json:"pricing_snapshot_id"`
	Meter    string `json:"meter"`
	Unit     string `json:"unit"`
	Quantity string `json:"quantity"`
	Outcome  string `json:"outcome"`
}
type Command struct {
	Request  string  `json:"request_id"`
	Cost     string  `json:"unit_cost"`
	Source   string  `json:"source_ref"`
	Quantity string  `json:"quantity"`
	Snapshot string  `json:"pricing_snapshot_id"`
	Amount   string  `json:"amount"`
	Reason   string  `json:"reason"`
	Events   []Event `json:"events"`
}
type ledger struct {
	ctx                                                                      context.Context
	tx                                                                       *sql.Tx
	id, mode, unit, meter, state                                             string
	uid                                                                      int64
	balance, held, paid, total, multiplier, exchange, base, divisor, minimum D
	live, enabled                                                            bool
}

func (l *ledger) exec(q string, args ...any) error {
	_, err := l.tx.ExecContext(l.ctx, q, args...)
	return err
}
func (l *ledger) row(q string, args ...any) *sql.Row { return l.tx.QueryRowContext(l.ctx, q, args...) }
func (l *ledger) load(service string) error {
	// The wallet is locked before any order or receivable, including on recharge.
	if err := l.row(`SELECT u.id,u.balance FROM users u JOIN billing_orders o ON o.user_id=u.id
 JOIN billing_products p ON p.id=o.product WHERE o.id=$1 AND ($2='' OR p.service_id=$2) AND u.deleted_at IS NULL FOR UPDATE OF u`, l.id, service).Scan(&l.uid, &l.balance); err != nil {
		return err
	}
	return l.row(`SELECT o.state,o.held,o.paid,o.amount,o.live,p.settlement_enabled,v.mode,v.unit,v.meter,v.divisor,v.minimum,v.unit_price,v.multiplier,v.exchange_rate
 FROM billing_orders o JOIN billing_products p ON p.id=o.product JOIN billing_price_versions v ON v.id=o.version_id WHERE o.id=$1 FOR UPDATE OF o`, l.id).Scan(&l.state, &l.held, &l.paid, &l.total, &l.live, &l.enabled, &l.mode, &l.unit, &l.meter, &l.divisor, &l.minimum, &l.base, &l.multiplier, &l.exchange)
}
func (l *ledger) log(kind string, v D, ref string) error {
	if v.IsZero() {
		return nil
	}
	return l.exec("INSERT INTO billing_transactions(order_id,kind,amount,reference) VALUES($1,$2,$3,$4)", l.id, kind, v, ref)
}
func (l *ledger) rate(id string) (D, error) {
	var rate D
	err := l.row("SELECT rate FROM billing_price_snapshots WHERE id=$1 AND order_id=$2", id, l.id).Scan(&rate)
	return rate, err
}
func (l *ledger) snapshot(c Command) (object, error) {
	if !identifier.MatchString(c.Source) {
		return nil, errInvalid
	}
	if l.mode != "cost_plus" && c.Cost == "" {
		c.Cost = "0"
	}
	cost, err := amount(c.Cost)
	if err != nil {
		return nil, err
	}
	base := l.base
	if l.mode == "cost_plus" {
		base = cost
	}
	rate := base.Mul(l.multiplier).Mul(l.exchange).Round(8)
	if !rate.IsPositive() {
		return nil, errInvalid
	}
	var id string
	err = l.row(`INSERT INTO billing_price_snapshots(id,order_id,source_ref,unit_cost,rate) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(order_id,source_ref) DO UPDATE SET source_ref=excluded.source_ref WHERE billing_price_snapshots.unit_cost=excluded.unit_cost RETURNING id`, token(), l.id, c.Source, cost, rate).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errConflict
	}
	return object{"pricing_snapshot_id": id, "rate": rate, "divisor": l.divisor, "unit": l.unit, "meter": l.meter}, err
}
func (l *ledger) usage(events []Event) error {
	if len(events) == 0 || len(events) > 500 {
		return errInvalid
	}
	for _, e := range events {
		if !identifier.MatchString(e.ID) || !identifier.MatchString(e.Item) || !identifier.MatchString(e.Attempt) || e.Meter != l.meter || e.Unit != l.unit {
			return errInvalid
		}
		qty, err := amount(e.Quantity)
		if err != nil {
			return err
		}
		rate, err := l.rate(e.Snapshot)
		if err != nil {
			return err
		}
		charge, err := price(l.mode, rate, l.divisor, l.minimum, qty)
		if err != nil {
			return err
		}
		switch e.Outcome {
		case "failed", "queued_cancelled":
			charge = decimal.Zero
		case "completed", "truncated", "cancelled":
		default:
			return errInvalid
		}
		var fp string
		err = l.row(`INSERT INTO billing_usage_events(order_id,event_id,item_id,attempt_id,snapshot_id,quantity,outcome,fingerprint,amount)
   VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT DO NOTHING RETURNING fingerprint`, l.id, e.ID, e.Item, e.Attempt, e.Snapshot, qty, e.Outcome, fingerprint(e), charge).Scan(&fp)
		if errors.Is(err, sql.ErrNoRows) {
			err = l.row("SELECT fingerprint FROM billing_usage_events WHERE order_id=$1 AND event_id=$2", l.id, e.ID).Scan(&fp)
		}
		if errors.Is(err, sql.ErrNoRows) || err == nil && fp != fingerprint(e) {
			return errConflict
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// All mutations are target-based. A retry cannot increase a reservation.
func (l *ledger) change(action string, c Command) (object, error) {
	if !identifier.MatchString(c.Request) {
		return nil, errInvalid
	}
	var existing []byte
	var hash string
	err := l.row("SELECT fingerprint,result FROM billing_operations WHERE order_id=$1 AND action=$2 AND request_id=$3", l.id, action, c.Request).Scan(&hash, &existing)
	if err == nil {
		if hash != fingerprint(c) {
			return nil, errConflict
		}
		var prior object
		err = json.Unmarshal(existing, &prior)
		return prior, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if l.state != "open" && action != "adjustments" {
		return nil, errConflict
	}
	if !l.enabled && l.live && (action == "adjustments" || action == "settle" || action == "close" || action == "reserve") {
		return nil, errDisabled
	}
	err = nil
	result := object{}
	balance, held := l.balance, l.held
	switch action {
	case "snapshots":
		result, err = l.snapshot(c)
	case "usage":
		err = l.usage(c.Events)
	case "reserve":
		var target D
		if len(c.Events) > 500 {
			return nil, errInvalid
		}
		for _, e := range c.Events {
			rate, err := l.rate(e.Snapshot)
			if err != nil {
				return nil, err
			}
			q, err := amount(e.Quantity)
			if err != nil {
				return nil, err
			}
			v, err := price(l.mode, rate, l.divisor, l.minimum, q)
			if err != nil {
				return nil, err
			}
			target = target.Add(v)
		}
		if l.live {
			l.held = min(target, positive(l.balance).Add(held))
			delta := l.held.Sub(held)
			l.balance = l.balance.Sub(delta)
			if delta.IsPositive() {
				err = l.log("hold", delta, c.Request)
			} else {
				err = l.log("release", delta.Abs(), c.Request)
			}
		}
		result["requested"] = target
	case "settle", "close":
		var due D
		if err = l.row(`WITH done AS (UPDATE billing_usage_events SET settled_at=now(), settlement_ref=$2 WHERE order_id=$1 AND settled_at IS NULL RETURNING amount)
     SELECT coalesce(sum(amount),0) FROM done`, l.id, c.Request).Scan(&due); err != nil {
			return nil, err
		}
		l.total = l.total.Add(due)
		if l.live {
			used := min(held, due)
			l.held = held.Sub(used)
			cash := min(positive(l.balance), due.Sub(used))
			l.balance = l.balance.Sub(cash)
			collected := used.Add(cash)
			l.paid = l.paid.Add(collected)
			if err = l.log("charge", collected, c.Request); err != nil {
				return nil, err
			}
			if err = l.log("debt", due.Sub(collected), c.Request); err != nil {
				return nil, err
			}
		} else {
			err = l.log("simulation", due, c.Request)
		}
		if action == "close" {
			l.state = "closed"
			if err == nil {
				err = l.log("release", l.held, c.Request)
			}
			l.balance = l.balance.Add(l.held)
			l.held = decimal.Zero
		}
	case "adjustments":
		v, e := amount(c.Amount)
		if e != nil || !v.IsPositive() || v.GreaterThan(l.total) || len(c.Reason) < 1 || len(c.Reason) > 256 {
			return nil, errInvalid
		}
		l.total = l.total.Sub(v)
		refund := positive(l.paid.Sub(l.total))
		l.paid = l.paid.Sub(refund)
		l.balance = l.balance.Add(refund)
		err = l.log("adjustment", v, c.Request+" "+c.Reason)
		if err == nil {
			err = l.log("refund", refund, c.Request)
		}
	default:
		return nil, errInvalid
	}
	if err != nil {
		return nil, err
	}
	if !l.balance.Equal(balance) || !l.held.Equal(held) {
		var check int
		if err = l.row(`UPDATE users SET balance=$1,frozen_balance=frozen_balance+$2,updated_at=now()
    WHERE id=$3 AND frozen_balance+$2>=0 RETURNING 1`, l.balance, l.held.Sub(held), l.uid).Scan(&check); err != nil {
			return nil, err
		}
	}
	if err = l.exec("UPDATE billing_orders SET amount=$1,paid=$2,held=$3,state=$4,updated_at=now() WHERE id=$5", l.total, l.paid, l.held, l.state, l.id); err != nil {
		return nil, err
	}
	debt := decimal.Zero
	if l.live {
		debt = l.total.Sub(l.paid)
		if err = l.exec(`INSERT INTO billing_receivables(order_id,outstanding) VALUES($1,$2)
    ON CONFLICT(order_id) DO UPDATE SET outstanding=excluded.outstanding`, l.id, debt); err != nil {
			return nil, err
		}
	}
	result["order_id"] = l.id
	result["state"] = l.state
	result["held"] = l.held
	result["amount"] = l.total
	result["paid"] = l.paid
	result["outstanding"] = debt
	result["live"] = l.live
	result["balance"] = l.balance
	raw, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	err = l.exec("INSERT INTO billing_operations VALUES($1,$2,$3,$4,$5)", l.id, action, c.Request, fingerprint(c), string(raw))
	return result, err
}
