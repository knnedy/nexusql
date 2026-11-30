-- A made-up bookshop for exploring NexusQL; SQLite, since the sample is a local file.
CREATE TABLE authors (id INTEGER PRIMARY KEY, name TEXT NOT NULL, country TEXT, born DATE);
CREATE TABLE publishers (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE, city TEXT);
CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT NOT NULL, isbn TEXT UNIQUE, author_id INTEGER NOT NULL REFERENCES authors (id), publisher_id INTEGER REFERENCES publishers (id) ON DELETE SET NULL, price_cents INTEGER NOT NULL CHECK (price_cents >= 0), published DATE, pages INTEGER);
CREATE TABLE genres (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE);
CREATE TABLE book_genres (book_id INTEGER NOT NULL REFERENCES books (id) ON DELETE CASCADE, genre_id INTEGER NOT NULL REFERENCES genres (id) ON DELETE CASCADE, PRIMARY KEY (book_id, genre_id));
CREATE TABLE customers (id INTEGER PRIMARY KEY, email TEXT NOT NULL UNIQUE, name TEXT NOT NULL, city TEXT, joined_at TIMESTAMP NOT NULL);
CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER NOT NULL REFERENCES customers (id), status TEXT NOT NULL CHECK (status IN ('pending','paid','shipped','refunded')), total_cents INTEGER NOT NULL, placed_at TIMESTAMP NOT NULL);
CREATE TABLE order_items (id INTEGER PRIMARY KEY, order_id INTEGER NOT NULL REFERENCES orders (id) ON DELETE CASCADE, book_id INTEGER NOT NULL REFERENCES books (id), qty INTEGER NOT NULL, price_cents INTEGER NOT NULL);
CREATE TABLE reviews (id INTEGER PRIMARY KEY, book_id INTEGER NOT NULL REFERENCES books (id) ON DELETE CASCADE, customer_id INTEGER NOT NULL REFERENCES customers (id), rating INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5), body TEXT, created_at TIMESTAMP NOT NULL);
CREATE TABLE shipments (id INTEGER PRIMARY KEY, order_id INTEGER NOT NULL REFERENCES orders (id), carrier TEXT NOT NULL, tracking TEXT, shipped_at TIMESTAMP);
CREATE TABLE stores (id INTEGER PRIMARY KEY, name TEXT NOT NULL, city TEXT NOT NULL);
CREATE TABLE inventory (store_id INTEGER NOT NULL REFERENCES stores (id), book_id INTEGER NOT NULL REFERENCES books (id), on_hand INTEGER NOT NULL, PRIMARY KEY (store_id, book_id));
