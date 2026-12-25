-- name: History :many
SELECT jsonb_build_object('_id',i.id::text,'user',o.user_id::text,'buy_count',i.quantity,
 'status',o.status,'price',i.price,'price_before_discount',i.price_before_discount,
 'product',p.product || jsonb_build_object('price',i.price,'price_before_discount',i.price_before_discount),
 'createdAt',o.created_at,'updatedAt',o.updated_at)::jsonb AS item
 FROM orders o JOIN order_items i ON i.order_id=o.id JOIN catalog p ON p.id=i.product_id
 WHERE o.user_id = @user_id AND (@status::smallint=0 OR o.status = @status) AND (@order_id::bigint=0 OR o.id = @order_id)
 ORDER BY o.id DESC,i.id;

-- name: CreateOrder :one
INSERT INTO orders(user_id) VALUES($1) RETURNING id;

-- name: LockProduct :one
SELECT quantity,price,price_before_discount FROM products WHERE id=$1 FOR UPDATE;

-- name: LockCart :one
SELECT quantity FROM cart_items WHERE user_id=$1 AND product_id=$2 FOR UPDATE;

-- name: Snapshot :exec
INSERT INTO order_items(order_id,product_id,quantity,price,price_before_discount)
 VALUES($1,$2,$3,$4,$5);

-- name: Sell :exec
UPDATE products SET quantity=quantity - @amount::integer,sold=sold + @amount::integer,updated_at=now() WHERE id = @id;

-- name: RemovePurchased :exec
DELETE FROM cart_items WHERE user_id=$1 AND product_id=$2;
