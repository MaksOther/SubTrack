CREATE TABLE plans (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL,
    price_cents BIGINT NOT NULL CHECK (price_cents > 0),
    period      TEXT NOT NULL CHECK (period IN ('monthly', 'yearly'))
);

CREATE TABLE subscribers (
    id         UUID PRIMARY KEY,
    email      TEXT NOT NULL UNIQUE,
    full_name  TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE subscriptions (
    id            UUID PRIMARY KEY,
    subscriber_id UUID NOT NULL REFERENCES subscribers(id),
    plan_id       UUID NOT NULL REFERENCES plans(id),
    status        TEXT NOT NULL CHECK (status IN ('active', 'past_due', 'canceled')),
    created_at    TIMESTAMPTZ NOT NULL,
    canceled_at   TIMESTAMPTZ
);

CREATE TABLE coupons (
    id               UUID PRIMARY KEY,
    code             TEXT NOT NULL UNIQUE,
    discount_percent INT NOT NULL CHECK (discount_percent BETWEEN 1 AND 100),
    expires_at       TIMESTAMPTZ NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL
);

CREATE TABLE payments (
    id              UUID PRIMARY KEY,
    subscription_id UUID NOT NULL REFERENCES subscriptions(id),
    coupon_id       UUID REFERENCES coupons(id),
    amount_cents    BIGINT NOT NULL,
    status          TEXT NOT NULL CHECK (status IN ('succeeded', 'failed')),
    attempt_number  INT NOT NULL,
    next_retry_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_subscriptions_status ON subscriptions(status);
CREATE INDEX idx_payments_subscription ON payments(subscription_id);
CREATE INDEX idx_payments_status_created ON payments(status, created_at);
