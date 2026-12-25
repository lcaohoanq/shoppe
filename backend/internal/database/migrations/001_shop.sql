-- +goose Up
CREATE TABLE users (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 email text UNIQUE NOT NULL, password_hash text NOT NULL,
 name text NOT NULL DEFAULT '', address text NOT NULL DEFAULT '', phone text NOT NULL DEFAULT '',
 avatar text NOT NULL DEFAULT '', date_of_birth date,
 gender text CHECK (gender IN ('MALE','FEMALE','OTHERS')),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE refresh_tokens (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 digest bytea UNIQUE NOT NULL, expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_by_user ON refresh_tokens(user_id);

CREATE TABLE categories (
 id bigint PRIMARY KEY, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL, name text NOT NULL
);
CREATE TABLE subcategories (
 id bigint PRIMARY KEY, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
 name text NOT NULL, category_id bigint NOT NULL REFERENCES categories
);
CREATE TABLE products (
 id bigint PRIMARY KEY, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
 description text NOT NULL, name text NOT NULL,
 price bigint NOT NULL CHECK(price >= 0), price_before_discount bigint NOT NULL CHECK(price_before_discount >= 0),
 quantity integer NOT NULL CHECK(quantity >= 0), rating real NOT NULL,
 sold bigint NOT NULL, view bigint NOT NULL, category_id bigint NOT NULL REFERENCES categories, shop_owner_id bigint NOT NULL
);
CREATE TABLE product_images (
 id bigint PRIMARY KEY, file_name text NOT NULL, file_size bigint NOT NULL, file_type text NOT NULL,
 image_url text NOT NULL, video_url text, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
 product_id bigint NOT NULL REFERENCES products
);
CREATE INDEX images_by_product ON product_images(product_id);
CREATE TABLE cart_items (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES users, product_id bigint NOT NULL REFERENCES products,
 quantity integer NOT NULL CHECK(quantity > 0), UNIQUE(user_id,product_id),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE orders (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES users, status smallint NOT NULL DEFAULT 1 CHECK(status BETWEEN 1 AND 5),
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX orders_by_user ON orders(user_id,status);
CREATE TABLE order_items (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 order_id bigint NOT NULL REFERENCES orders, product_id bigint NOT NULL REFERENCES products,
 quantity integer NOT NULL CHECK(quantity > 0), price bigint NOT NULL, price_before_discount bigint NOT NULL,
 UNIQUE(order_id,product_id)
);

CREATE VIEW catalog AS
SELECT p.*, jsonb_build_object(
 'id',p.id::text,'name',p.name,'description',p.description,'price',p.price,
 'price_before_discount',p.price_before_discount,'quantity',p.quantity,'sold',p.sold,
 'view',p.view,'rating',p.rating,'shop_owner_id',p.shop_owner_id,
 'createdAt',p.created_at,'updatedAt',p.updated_at,
 'category',jsonb_build_object('_id',c.id::text,'id',c.id,'name',c.name),
 'images',coalesce(media.images,'[]'::jsonb),'image',coalesce(media.images #>> '{0,media_meta,image_url}','')
) AS product
FROM products p JOIN categories c ON c.id=p.category_id
LEFT JOIN LATERAL (
 SELECT jsonb_agg(jsonb_build_object('id',i.id,'product_id',i.product_id,
 'media_meta',to_jsonb(i)-'id'-'product_id') ORDER BY i.id) AS images
 FROM product_images i WHERE i.product_id=p.id
) media ON true;

-- +goose Down
DROP VIEW catalog;
DROP TABLE order_items, orders, cart_items, product_images, products, subcategories, categories, refresh_tokens, users;
