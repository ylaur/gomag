CREATE TABLE users (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20) NULL,
    bio VARCHAR(500) NOT NULL DEFAULT '',
    avatar_url VARCHAR(512) NULL,
    is_public BOOLEAN NOT NULL DEFAULT TRUE,
    role VARCHAR(20) NOT NULL DEFAULT 'customer',
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    CONSTRAINT chk_users_role CHECK (role IN ('customer', 'admin')),
    CONSTRAINT chk_users_status CHECK (status IN ('active', 'blocked', 'deleted')),
    CONSTRAINT chk_users_email CHECK (email COLLATE utf8mb4_bin = LOWER(email) COLLATE utf8mb4_bin AND LOCATE('@', email) > 1)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE addresses (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    recipient VARCHAR(150) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    county VARCHAR(100) NOT NULL,
    city VARCHAR(100) NOT NULL,
    street VARCHAR(255) NOT NULL,
    postal_code VARCHAR(20) NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    default_user_id BIGINT GENERATED ALWAYS AS (
                        CASE WHEN is_default THEN user_id ELSE NULL END
                    ) VIRTUAL,
    KEY idx_addresses_user (user_id),
    UNIQUE KEY uq_addresses_default (default_user_id),
    CONSTRAINT fk_addresses_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE categories (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    parent_id BIGINT NULL,
    name VARCHAR(120) NOT NULL,
    slug VARCHAR(150) NOT NULL UNIQUE,
    KEY idx_categories_parent (parent_id),
    CONSTRAINT fk_categories_parent FOREIGN KEY (parent_id) REFERENCES categories (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE products (
    id BIGINT  NOT NULL AUTO_INCREMENT PRIMARY KEY,
    category_id BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL UNIQUE,
    description TEXT NULL,
    image_url VARCHAR(512) NULL,
    specs JSON NULL,
    price_bani BIGINT NOT NULL,
    discount_percent INT NOT NULL DEFAULT 0,
    discount_starts_at DATETIME NULL,
    discount_ends_at DATETIME NULL,
    stock INT  NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY idx_products_category_status_price (category_id, status, price_bani),
    KEY idx_products_status_created (status, created_at),
    FULLTEXT KEY idx_products_search (name, description),
    CONSTRAINT chk_products_price CHECK (price_bani > 0),
    CONSTRAINT chk_products_discount_pct CHECK (discount_percent BETWEEN 0 AND 90),
    CONSTRAINT chk_products_discount_dates CHECK (
        (discount_starts_at IS NULL AND discount_ends_at IS NULL)
        OR (discount_starts_at IS NOT NULL AND discount_ends_at IS NOT NULL AND discount_ends_at > discount_starts_at)
    ),
    CONSTRAINT chk_products_stock CHECK (stock >= 0),
    CONSTRAINT chk_products_status CHECK (status IN ('draft', 'active', 'archived')),
    CONSTRAINT fk_products_category FOREIGN KEY (category_id) REFERENCES categories (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE reviews (
    id BIGINT  NOT NULL AUTO_INCREMENT PRIMARY KEY,
    product_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    rating TINYINT NOT NULL,
    title VARCHAR(150) NOT NULL DEFAULT '',
    body VARCHAR(2000) NOT NULL DEFAULT '',
    is_hidden BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_reviews_product_user (product_id, user_id),
    KEY idx_reviews_user (user_id),
    CONSTRAINT chk_reviews_rating CHECK (rating BETWEEN 1 AND 5),
    CONSTRAINT fk_reviews_product FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE,
    CONSTRAINT fk_reviews_user FOREIGN KEY (user_id) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE vouchers (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    kind VARCHAR(20) NOT NULL,
    value BIGINT NOT NULL,
    min_order_bani BIGINT NOT NULL DEFAULT 0,
    max_uses INT NULL,
    used_count INT NOT NULL DEFAULT 0,
    assigned_user_id BIGINT NULL,
    starts_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ends_at DATETIME NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_vouchers_user (assigned_user_id),
    CONSTRAINT chk_vouchers_code CHECK (code COLLATE utf8mb4_bin = UPPER(code) COLLATE utf8mb4_bin),
    CONSTRAINT chk_vouchers_kind CHECK (kind IN ('percent', 'fixed')),
    CONSTRAINT chk_vouchers_value CHECK (value > 0 AND (kind <> 'percent' OR value <= 100)),
    CONSTRAINT chk_vouchers_min_order CHECK (min_order_bani >= 0),
    CONSTRAINT chk_vouchers_max_uses CHECK (max_uses IS NULL OR max_uses > 0),
    CONSTRAINT chk_vouchers_used_count CHECK (used_count >= 0 AND (max_uses IS NULL OR used_count <= max_uses)),
    CONSTRAINT chk_vouchers_dates CHECK (ends_at > starts_at),
    CONSTRAINT fk_vouchers_user FOREIGN KEY (assigned_user_id) REFERENCES users (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE cart_items (
    user_id BIGINT NOT NULL,
    product_id BIGINT NOT NULL,
    quantity INT NOT NULL,
    added_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, product_id),
    KEY idx_cart_items_product (product_id),
    CONSTRAINT chk_cart_items_qty CHECK (quantity > 0),
    CONSTRAINT fk_cart_items_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT fk_cart_items_product FOREIGN KEY (product_id) REFERENCES products (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE orders (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    voucher_id BIGINT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    subtotal_bani BIGINT NOT NULL,
    discount_bani BIGINT NOT NULL DEFAULT 0,
    shipping_bani BIGINT NOT NULL DEFAULT 0,
    total_bani BIGINT GENERATED ALWAYS AS (
                               subtotal_bani - discount_bani + shipping_bani
                           ) STORED,
    active_voucher_user_id BIGINT GENERATED ALWAYS AS (
                               CASE WHEN voucher_id IS NOT NULL AND status <> 'cancelled'
                                    THEN user_id ELSE NULL END
                           ) STORED,
    ship_recipient VARCHAR(150) NOT NULL,
    ship_phone VARCHAR(20) NOT NULL,
    ship_county VARCHAR(100) NOT NULL,
    ship_city VARCHAR(100) NOT NULL,
    ship_street VARCHAR(255) NOT NULL,
    ship_postal_code VARCHAR(20) NULL,
    courier VARCHAR(100) NULL,
    awb VARCHAR(64) NULL UNIQUE,
    shipped_at DATETIME NULL,
    delivered_at DATETIME NULL,
    placed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_orders_user_voucher (active_voucher_user_id, voucher_id),
    KEY idx_orders_user (user_id, placed_at),
    KEY idx_orders_status (status, placed_at),
    KEY idx_orders_voucher (voucher_id),
    CONSTRAINT chk_orders_status CHECK (status IN ('pending', 'confirmed', 'packed', 'shipped', 'delivered', 'returned', 'cancelled')),
    CONSTRAINT chk_orders_subtotal CHECK (subtotal_bani >= 0),
    CONSTRAINT chk_orders_discount CHECK (discount_bani >= 0 AND discount_bani <= subtotal_bani),
    CONSTRAINT chk_orders_shipping CHECK (shipping_bani >= 0),
    CONSTRAINT chk_orders_delivered CHECK (status <> 'delivered' OR delivered_at IS NOT NULL),
    CONSTRAINT fk_orders_user FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_orders_voucher FOREIGN KEY (voucher_id) REFERENCES vouchers (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE order_items (
    order_id BIGINT NOT NULL,
    product_id BIGINT NOT NULL,
    product_name VARCHAR(255) NOT NULL,
    unit_price_bani BIGINT NOT NULL,
    quantity INT NOT NULL,
    line_total_bani BIGINT GENERATED ALWAYS AS (unit_price_bani * quantity) STORED,
    PRIMARY KEY (order_id, product_id),
    KEY idx_order_items_product (product_id),
    CONSTRAINT chk_order_items_price CHECK (unit_price_bani > 0),
    CONSTRAINT chk_order_items_qty CHECK (quantity > 0),
    CONSTRAINT fk_order_items_order FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE,
    CONSTRAINT fk_order_items_product FOREIGN KEY (product_id) REFERENCES products (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE payments (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    order_id BIGINT NOT NULL,
    method VARCHAR(30) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    amount_bani BIGINT NOT NULL,
    provider_ref VARCHAR(128) NULL UNIQUE,
    paid_order_id BIGINT GENERATED ALWAYS AS (
                      CASE WHEN status = 'paid' THEN order_id ELSE NULL END
                  ) VIRTUAL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    paid_at DATETIME NULL,
    KEY idx_payments_order (order_id),
    UNIQUE KEY uq_payments_paid (paid_order_id),
    CONSTRAINT chk_payments_method CHECK (method IN ('card', 'cash_on_delivery', 'bank_transfer')),
    CONSTRAINT chk_payments_status CHECK (status IN ('pending', 'paid', 'failed', 'cancelled', 'refunded')),
    CONSTRAINT chk_payments_amount CHECK (amount_bani >= 0),
    CONSTRAINT chk_payments_paid_at CHECK (status NOT IN ('paid', 'refunded') OR paid_at IS NOT NULL),
    CONSTRAINT fk_payments_order FOREIGN KEY (order_id) REFERENCES orders (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE VIEW catalog AS
SELECT p.id,
       p.name,
       p.slug,
       p.category_id,
       p.image_url,
       p.specs,
       p.price_bani AS full_price_bani,
       CASE
           WHEN p.discount_percent > 0
                AND (p.discount_starts_at IS NULL
                OR (UTC_TIMESTAMP() >= p.discount_starts_at
                AND UTC_TIMESTAMP() < p.discount_ends_at))
           THEN p.discount_percent ELSE 0
       END AS discount_percent,
       CAST(
           GREATEST(
               1,
               ROUND(
                   p.price_bani * (
                       100 - CASE
                                WHEN p.discount_percent > 0
                                    AND (p.discount_starts_at IS NULL
                                    OR (UTC_TIMESTAMP() >= p.discount_starts_at
                                    AND UTC_TIMESTAMP() < p.discount_ends_at))
                                THEN p.discount_percent ELSE 0
                             END
                   ) / 100.0
               )
           ) AS SIGNED
       ) AS price_bani,
       p.stock,
       COALESCE(r.avg_rating, 0) AS avg_rating,
       COALESCE(r.review_count, 0) AS review_count,
       p.created_at,
       p.updated_at
FROM products p
LEFT JOIN (
    SELECT product_id,
           ROUND(AVG(rating), 2) AS avg_rating,
           COUNT(*) AS review_count
    FROM reviews
    WHERE is_hidden = FALSE
    GROUP BY product_id
    ) r ON r.product_id = p.id
WHERE p.status = 'active';