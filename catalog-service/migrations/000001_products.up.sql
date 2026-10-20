CREATE TABLE products (
 id BIGSERIAL PRIMARY KEY,
 name TEXT NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 200),
 price_minor BIGINT NOT NULL CHECK (price_minor BETWEEN 1 AND 99999999),
 currency TEXT NOT NULL CHECK (currency IN ('usd','cad','eur','gbp')),
 active BOOLEAN NOT NULL DEFAULT true,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
