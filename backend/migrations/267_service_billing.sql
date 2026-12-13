-- External services share the wallet but never impersonate model API keys.
CREATE TABLE billing_services (
  id text PRIMARY KEY, key_hash text UNIQUE, can_adjust boolean NOT NULL DEFAULT false, enabled boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE billing_products (
  id text PRIMARY KEY, service_id text NOT NULL REFERENCES billing_services,
  pilot_user bigint CHECK (pilot_user>0), accepting boolean NOT NULL DEFAULT false, live boolean NOT NULL DEFAULT false,
  settlement_enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE billing_price_versions (
  id bigserial PRIMARY KEY, product text NOT NULL REFERENCES billing_products,
  mode text NOT NULL CHECK(mode IN ('duration','count','quantity','cost_plus','fixed')),
  unit text NOT NULL, meter text NOT NULL, divisor numeric(20,8) NOT NULL CHECK(divisor>0),
  unit_price numeric(20,8) NOT NULL CHECK(unit_price>=0),
  multiplier numeric(20,8) NOT NULL CHECK(multiplier>0),
  exchange_rate numeric(20,8) NOT NULL CHECK(exchange_rate>0),
  minimum numeric(20,8) NOT NULL DEFAULT 0 CHECK(minimum>=0),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX billing_version_lookup ON billing_price_versions(product,id DESC);
CREATE TABLE billing_authorizations (
  user_id bigint REFERENCES users, product text REFERENCES billing_products,
  enabled boolean NOT NULL, order_alert numeric(20,8) NOT NULL CHECK(order_alert>=0),
  daily_alert numeric(20,8) NOT NULL CHECK(daily_alert>=0),
  warn_low boolean NOT NULL DEFAULT true, warn_limit boolean NOT NULL DEFAULT true, show_summary boolean NOT NULL DEFAULT true,
  updated_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(user_id,product)
);
CREATE TABLE billing_grants (
  digest text PRIMARY KEY, user_id bigint NOT NULL REFERENCES users, product text NOT NULL REFERENCES billing_products,
  scope text NOT NULL, binding text NOT NULL, expires_at timestamptz NOT NULL
);
CREATE INDEX billing_grant_expiry ON billing_grants(expires_at);
CREATE TABLE billing_orders (
  id text PRIMARY KEY, user_id bigint NOT NULL REFERENCES users, product text NOT NULL REFERENCES billing_products,
  parent_id text REFERENCES billing_orders, request_id text NOT NULL, fingerprint text NOT NULL, version_id bigint NOT NULL REFERENCES billing_price_versions,
  live boolean NOT NULL, state text NOT NULL DEFAULT 'open' CHECK(state IN ('open','closed')),
  held numeric(20,8) NOT NULL DEFAULT 0 CHECK(held>=0), amount numeric(20,8) NOT NULL DEFAULT 0 CHECK(amount>=0),
  paid numeric(20,8) NOT NULL DEFAULT 0 CHECK(paid>=0 AND paid<=amount),
  estimated numeric(20,8) NOT NULL DEFAULT 0 CHECK(estimated>=0),
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE(user_id,product,request_id)
);
CREATE INDEX billing_owner_date ON billing_orders(user_id,created_at DESC);
CREATE TABLE billing_price_snapshots (
  id text PRIMARY KEY, order_id text NOT NULL REFERENCES billing_orders, source_ref text NOT NULL,
  unit_cost numeric(20,8) NOT NULL CHECK(unit_cost>=0), rate numeric(20,8) NOT NULL CHECK(rate>0),
  created_at timestamptz NOT NULL DEFAULT now(), UNIQUE(order_id,source_ref)
);
CREATE TABLE billing_usage_events (
  order_id text NOT NULL REFERENCES billing_orders, event_id text NOT NULL, item_id text NOT NULL,
  attempt_id text NOT NULL, snapshot_id text NOT NULL REFERENCES billing_price_snapshots,
  quantity numeric(20,8) NOT NULL CHECK(quantity>=0), outcome text NOT NULL, fingerprint text NOT NULL,
  amount numeric(20,8) NOT NULL CHECK(amount>=0), created_at timestamptz NOT NULL DEFAULT now(), settled_at timestamptz, settlement_ref text,
  PRIMARY KEY(order_id,event_id), UNIQUE(order_id,item_id,attempt_id)
);
CREATE UNIQUE INDEX billing_one_success ON billing_usage_events(order_id,item_id) WHERE outcome IN ('completed','truncated','cancelled');
CREATE INDEX billing_usage_page ON billing_usage_events(order_id,created_at DESC,event_id);
CREATE INDEX billing_unsettled ON billing_usage_events(order_id) WHERE settled_at IS NULL;
CREATE TABLE billing_transactions (
  id bigserial PRIMARY KEY, order_id text NOT NULL REFERENCES billing_orders, kind text NOT NULL,
  amount numeric(20,8) NOT NULL CHECK(amount>=0), reference text NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX billing_tx_order ON billing_transactions(order_id,id DESC);
CREATE TABLE billing_receivables (
  order_id text PRIMARY KEY REFERENCES billing_orders, outstanding numeric(20,8) NOT NULL CHECK(outstanding>=0),
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE billing_anomalies (
  id bigserial PRIMARY KEY, order_id text NOT NULL REFERENCES billing_orders,
  operation text NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE billing_operations (
  order_id text REFERENCES billing_orders, action text, request_id text, fingerprint text NOT NULL, result jsonb NOT NULL,
  PRIMARY KEY(order_id,action,request_id)
);
INSERT INTO billing_services(id) VALUES('zerowall');
INSERT INTO billing_products(id,service_id) VALUES('cellgemma','zerowall');
INSERT INTO billing_price_versions(product,mode,unit,meter,divisor,unit_price,multiplier,exchange_rate)
VALUES('cellgemma','cost_plus','second','compute_time',3600,0,1.5,1);

-- Balance redemption and payment fulfillment both increase total_recharged
-- while holding the wallet row. Keep the gross recharge and apply only the new credit.
CREATE FUNCTION billing_apply_credit() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  funds numeric := least(NEW.total_recharged-OLD.total_recharged,NEW.balance-OLD.balance,NEW.balance);
  portion numeric;
  debt record;
BEGIN
  IF funds<=0 THEN RETURN NEW; END IF;
  FOR debt IN SELECT r.order_id,r.outstanding FROM billing_receivables r JOIN billing_orders o ON o.id=r.order_id
    WHERE o.user_id=NEW.id AND r.outstanding>0 ORDER BY r.created_at,r.order_id FOR UPDATE OF r
  LOOP
    portion := least(funds,debt.outstanding);
    UPDATE billing_receivables SET outstanding=outstanding-portion WHERE order_id=debt.order_id;
    UPDATE billing_orders SET paid=paid+portion,updated_at=now() WHERE id=debt.order_id;
    INSERT INTO billing_transactions(order_id,kind,amount,reference) VALUES(debt.order_id,'repayment',portion,txid_current()::text);
    NEW.balance := NEW.balance-portion;
    funds := funds-portion;
    EXIT WHEN funds<=0;
  END LOOP;
  RETURN NEW;
END $$;
CREATE TRIGGER billing_on_recharge BEFORE UPDATE OF total_recharged ON users FOR EACH ROW
WHEN (NEW.total_recharged>OLD.total_recharged) EXECUTE FUNCTION billing_apply_credit();
