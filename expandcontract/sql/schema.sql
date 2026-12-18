CREATE TABLE users (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       text NOT NULL,
    phone      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE orders (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES users (id),
    merchant_id bigint NOT NULL,
    total_price integer NOT NULL,
    status      text NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending', 'cooking', 'delivering', 'done', 'cancelled')),
    address     text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

INSERT INTO users (name, phone) VALUES ('test user', '0800000000');
