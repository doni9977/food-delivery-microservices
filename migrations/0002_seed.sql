CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  email VARCHAR(255) UNIQUE NOT NULL,
  password_hash VARCHAR(255) NOT NULL,
  name VARCHAR(255) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS addresses (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  address TEXT NOT NULL,
  is_default BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS restaurants (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  address VARCHAR(255) NOT NULL,
  rating REAL NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS menu_items (
  id BIGSERIAL PRIMARY KEY,
  restaurant_id BIGINT NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  price NUMERIC(10, 2) NOT NULL
);

CREATE TABLE IF NOT EXISTS reviews (
  id BIGSERIAL PRIMARY KEY,
  restaurant_id BIGINT NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
  user_id BIGINT NOT NULL,
  rating INT NOT NULL,
  comment TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS orders (
  id VARCHAR(255) PRIMARY KEY,
  user_id VARCHAR(255) NOT NULL,
  restaurant_id VARCHAR(255) NOT NULL,
  status VARCHAR(50) NOT NULL,
  courier_id VARCHAR(255)
);

CREATE TABLE IF NOT EXISTS order_items (
  order_id VARCHAR(255) NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
  item_id VARCHAR(255) NOT NULL,
  name VARCHAR(255) NOT NULL,
  quantity INT NOT NULL,
  price NUMERIC(10, 2) NOT NULL,
  PRIMARY KEY (order_id, item_id)
);

CREATE TABLE IF NOT EXISTS payment_intents (
  id VARCHAR(255) PRIMARY KEY,
  order_id VARCHAR(255) NOT NULL,
  user_id VARCHAR(255) NOT NULL,
  amount NUMERIC(10, 2) NOT NULL,
  currency VARCHAR(10) NOT NULL,
  status VARCHAR(50) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payments (
  id VARCHAR(255) PRIMARY KEY,
  order_id VARCHAR(255) NOT NULL,
  user_id VARCHAR(255) NOT NULL,
  amount NUMERIC(10, 2) NOT NULL,
  currency VARCHAR(10) NOT NULL,
  status VARCHAR(50) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payment_methods (
  id VARCHAR(255) PRIMARY KEY,
  user_id VARCHAR(255) NOT NULL,
  last4 VARCHAR(4) NOT NULL,
  exp_month INT NOT NULL,
  exp_year INT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payment_history (
  id BIGSERIAL PRIMARY KEY,
  payment_id VARCHAR(255) NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
  status VARCHAR(50) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO users (email, password_hash, name) VALUES
  ('admin@qoldaeda.kz', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Администратор'),
  ('user1@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Алия Бекова'),
  ('user2@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'Данияр Сейткали')
ON CONFLICT (email) DO NOTHING;

INSERT INTO restaurants (name, address, rating) VALUES
  ('Burger Brothers', 'пр. Достык, 117, Алматы', 4.7),
  ('Sushi Nomad', 'ул. Панфилова, 58, Алматы', 4.8),
  ('La Piazza', 'пр. Аль-Фараби, 77/8, Алматы', 4.6);

WITH r AS (SELECT id FROM restaurants WHERE name = 'Burger Brothers')
INSERT INTO menu_items (restaurant_id, name, price) VALUES
  ((SELECT id FROM r), 'Classic Smash Burger', 2490),
  ((SELECT id FROM r), 'BBQ Bacon Burger', 2990),
  ((SELECT id FROM r), 'Mushroom Swiss Burger', 2790),
  ((SELECT id FROM r), 'Двойной Чизбургер', 3290),
  ((SELECT id FROM r), 'Картофель фри Large', 890);

WITH r AS (SELECT id FROM restaurants WHERE name = 'Sushi Nomad')
INSERT INTO menu_items (restaurant_id, name, price) VALUES
  ((SELECT id FROM r), 'Ролл Филадельфия', 2990),
  ((SELECT id FROM r), 'Ролл Калифорния', 2490),
  ((SELECT id FROM r), 'Ролл Дракон', 3290),
  ((SELECT id FROM r), 'Ролл Спайси Тунец', 2790),
  ((SELECT id FROM r), 'Сашими Лосось (8 шт)', 3490);

WITH r AS (SELECT id FROM restaurants WHERE name = 'La Piazza')
INSERT INTO menu_items (restaurant_id, name, price) VALUES
  ((SELECT id FROM r), 'Пицца Маргарита', 2290),
  ((SELECT id FROM r), 'Пицца Пепперони', 2790),
  ((SELECT id FROM r), 'Пицца Четыре Сыра', 2990),
  ((SELECT id FROM r), 'Пицца BBQ Курица', 2890),
  ((SELECT id FROM r), 'Пицца Овощная', 2490);
