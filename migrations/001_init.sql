CREATE TABLE categories
(
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    slug        VARCHAR(100) UNIQUE,
    created_at  TIMESTAMP DEFAULT NOW()
);

CREATE TABLE pharmacies
(
    id            SERIAL PRIMARY KEY,
    name          VARCHAR(150) NOT NULL,
    address       TEXT         NOT NULL,
    avg_rating    NUMERIC(3, 2),
    reviews_count INTEGER      NOT NULL DEFAULT 0,
    phone         VARCHAR(20),
    working_hours VARCHAR(50),
    rating        REAL CHECK (rating BETWEEN 0 AND 5),
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE
);


CREATE TABLE roles
(
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(50) NOT NULL UNIQUE,
    description TEXT
);

CREATE TABLE users
(
    id            SERIAL PRIMARY KEY,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    full_name     VARCHAR(255) NOT NULL,
    phone         VARCHAR(20),
    role_id       INTEGER      NOT NULL REFERENCES roles (id) ON DELETE RESTRICT,
    pharmacy_id   INTEGER      REFERENCES pharmacies (id) ON DELETE SET NULL,
    created_at    TIMESTAMP DEFAULT NOW()
);

CREATE TABLE products
(
    id                    SERIAL PRIMARY KEY,
    name                  VARCHAR(255) NOT NULL,
    inn                   VARCHAR(255),
    manufacturer          VARCHAR(255),
    category_id           INTEGER      NOT NULL REFERENCES categories (id) ON DELETE RESTRICT,
    form                  VARCHAR(100),
    dosage                VARCHAR(100),
    prescription_required BOOLEAN      NOT NULL DEFAULT FALSE,
    description           TEXT
);

CREATE TABLE stock
(
    id          SERIAL PRIMARY KEY,
    pharmacy_id INTEGER        NOT NULL REFERENCES pharmacies (id) ON DELETE CASCADE,
    product_id  INTEGER        NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    price       DECIMAL(10, 2) NOT NULL CHECK (price > 0),
    quantity    INTEGER        NOT NULL CHECK (quantity >= 0),
    last_update TIMESTAMP DEFAULT NOW()
);

CREATE TABLE orders
(
    id           SERIAL PRIMARY KEY,
    user_id      INTEGER        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    pharmacy_id  INTEGER        NOT NULL REFERENCES pharmacies (id) ON DELETE RESTRICT,
    status       VARCHAR(20)    NOT NULL CHECK (status IN ('created', 'confirmed', 'completed', 'cancelled')),
    total_amount DECIMAL(12, 2) NOT NULL CHECK (total_amount >= 0),
    created_at   TIMESTAMP DEFAULT NOW(),
    updated_at   TIMESTAMP  DEFAULT NOW()
);

CREATE TABLE order_items
(
    id             SERIAL PRIMARY KEY,
    order_id       INTEGER        NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    stock_id       INTEGER        NOT NULL REFERENCES stock (id) ON DELETE RESTRICT,
    quantity       INTEGER        NOT NULL CHECK (quantity > 0),
    price_at_order DECIMAL(10, 2) NOT NULL CHECK (price_at_order > 0)
);
--пока оставлю отзывы только на лекарство, потом еще мб добавлю на аптеки

CREATE TABLE pharmacy_reviews
(
    id SERIAL PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    pharmacy_id INTEGER NOT NULL REFERENCES pharmacies (id) ON DELETE CASCADE,
    rating      SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment     TEXT,
    created_at  TIMESTAMP DEFAULT NOW(),
    UNIQUE (user_id, pharmacy_id)
);

CREATE TABLE prescriptions
(
    id          SERIAL PRIMARY KEY,
    user_id     INTEGER      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    product_id  INTEGER       NOT NULL REFERENCES products (id) ON DELETE RESTRICT,
    doctor_name VARCHAR(255) NOT NULL,
    issue_date  DATE         NOT NULL,
    expiry_date DATE         NOT NULL,
    is_used     BOOLEAN      NOT NULL DEFAULT FALSE,
    CHECK (expiry_date >= issue_date)
);

CREATE TABLE audit_log
(
    id          SERIAL PRIMARY KEY,
    table_name  VARCHAR(100) NOT NULL,
    record_id   INTEGER      NOT NULL,
    operation   VARCHAR(10)  NOT NULL CHECK (operation IN ('INSERT', 'UPDATE', 'DELETE')),
    old_values  JSON,
    new_values  JSON,
    chanched_by INTEGER      REFERENCES users(id) ON DELETE SET NULL,
    changed_at  TIMESTAMP DEFAULT NOW()
);

INSERT INTO roles (id, name) VALUES
    (1, 'client'),
    (2, 'pharmacist');

INSERT INTO categories (name, description) VALUES
    ('Обезболивающие', 'Средства для снятия боли'),
    ('Антибиотики', 'Противомикробные препараты'),
    ('Витамины', 'БАД и витаминные комплексы');

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_products_category ON products(category_id);
CREATE INDEX idx_stock_pharmacy_product ON stock(pharmacy_id, product_id);
CREATE INDEX idx_orders_user ON orders(user_id);
CREATE INDEX idx_orders_pharmacy ON orders(pharmacy_id);
CREATE INDEX idx_pharmacy_reviews_pharmacy ON pharmacy_reviews(pharmacy_id);
CREATE INDEX idx_audit_table_record ON audit_log(table_name, record_id);
CREATE INDEX idx_orders_pharmacy_status ON orders(pharmacy_id, status);



CREATE OR REPLACE FUNCTION update_pharmacy_rating() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' OR TG_OP = 'UPDATE' THEN
        UPDATE pharmacies
        SET avg_rating = (
            SELECT AVG(rating)::numeric(3,2)
            FROM pharmacy_reviews
            WHERE pharmacy_id = NEW.pharmacy_id
        ),
            reviews_count = (
                SELECT COUNT(*)
                FROM pharmacy_reviews
                WHERE pharmacy_id = NEW.pharmacy_id
            )
        WHERE id = NEW.pharmacy_id;
        RETURN NEW;

    ELSIF TG_OP = 'DELETE' THEN
        UPDATE pharmacies
        SET avg_rating = (
            SELECT AVG(rating)::numeric(3,2)
            FROM pharmacy_reviews
            WHERE pharmacy_id = OLD.pharmacy_id
        ),
            reviews_count = (
                SELECT COUNT(*)
                FROM pharmacy_reviews
                WHERE pharmacy_id = OLD.pharmacy_id
            )
        WHERE id = OLD.pharmacy_id;
        RETURN OLD;
    END IF;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_update_pharmacy_rating
    AFTER INSERT OR UPDATE OR DELETE ON pharmacy_reviews
    FOR EACH ROW EXECUTE FUNCTION update_pharmacy_rating();

CREATE OR REPLACE FUNCTION audit_orders() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO audit_log(table_name, record_id, operation, old_values, new_values, chanched_by, changed_at)
        VALUES (
                   'orders',
                   NEW.id,
                   'INSERT',
                   NULL,
                   to_jsonb(NEW),
                   NULL,
                   NOW()
               );
        RETURN NEW;

    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO audit_log(table_name, record_id, operation, old_values, new_values, chanched_by, changed_at)
        VALUES (
                   'orders',
                   NEW.id,
                   'UPDATE',
                   to_jsonb(OLD),
                   to_jsonb(NEW),
                   NULL,
                   NOW()
               );
        RETURN NEW;

    ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO audit_log(table_name, record_id, operation, old_values, new_values, chanched_by, changed_at)
        VALUES (
                   'orders',
                   OLD.id,
                   'DELETE',
                   to_jsonb(OLD),
                   NULL,
                   NULL,
                   NOW()
               );
        RETURN OLD;
    END IF;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_audit_orders
    AFTER INSERT OR UPDATE OR DELETE ON orders
    FOR EACH ROW EXECUTE FUNCTION audit_orders();


CREATE OR REPLACE FUNCTION audit_stock() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO audit_log(table_name, record_id, operation, old_values, new_values, chanched_by, changed_at)
        VALUES (
                   'stock',
                   NEW.id,
                   'INSERT',
                   NULL,
                   to_jsonb(NEW),
                   NULL,
                   NOW()
               );
        RETURN NEW;

    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO audit_log(table_name, record_id, operation, old_values, new_values, chanched_by, changed_at)
        VALUES (
                   'stock',
                   NEW.id,
                   'UPDATE',
                   to_jsonb(OLD),
                   to_jsonb(NEW),
                   NULL,
                   NOW()
               );
        RETURN NEW;

    ELSIF TG_OP = 'DELETE' THEN
        INSERT INTO audit_log(table_name, record_id, operation, old_values, new_values, chanched_by, changed_at)
        VALUES (
                   'stock',
                   OLD.id,
                   'DELETE',
                   to_jsonb(OLD),
                   NULL,
                   NULL,
                   NOW()
               );
        RETURN OLD;
    END IF;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_audit_stock
    AFTER INSERT OR UPDATE OR DELETE ON stock
    FOR EACH ROW EXECUTE FUNCTION audit_stock();


CREATE OR REPLACE VIEW pharmacy_sales_view AS
SELECT
    ph.id   AS pharmacy_id,
    ph.name AS pharmacy_name,
    COUNT(o.id)                  AS orders_count,
    COALESCE(SUM(o.total_amount), 0)::numeric(12,2) AS total_amount
FROM pharmacies ph
    LEFT JOIN orders o
    ON o.pharmacy_id = ph.id
    AND o.status = 'completed'
GROUP BY ph.id, ph.name;


CREATE OR REPLACE VIEW product_sales_view AS
SELECT
    p.id   AS product_id,
    p.name AS product_name,
    COUNT(DISTINCT oi.order_id)          AS orders_count,
    COALESCE(SUM(oi.quantity), 0)        AS total_quantity,
    COALESCE(SUM(oi.quantity * oi.price_at_order), 0)::numeric(14,2) AS total_amount
FROM products p
         JOIN stock s       ON s.product_id = p.id
         JOIN order_items oi ON oi.stock_id = s.id
         JOIN orders o      ON o.id = oi.order_id AND o.status = 'completed'
GROUP BY p.id, p.name;

CREATE OR REPLACE VIEW active_reservations_view AS
SELECT
    ph.id   AS pharmacy_id,
    ph.name AS pharmacy_name,
    COUNT(o.id)                  AS active_orders_count,
    COALESCE(SUM(o.total_amount), 0)::numeric(12,2) AS active_total_amount
FROM pharmacies ph
         LEFT JOIN orders o
                   ON o.pharmacy_id = ph.id
                       AND o.status IN ('created', 'confirmed')
GROUP BY ph.id, ph.name;



