-- name: CartItems :many
SELECT jsonb_build_object('_id',c.id::text,'user',c.user_id::text,'buy_count',c.quantity,
 'status',-1,'price',p.price,'price_before_discount',p.price_before_discount,'product',p.product,
 'createdAt',c.created_at,'updatedAt',c.updated_at)::jsonb AS item
 FROM cart_items c JOIN catalog p ON p.id=c.product_id
 WHERE c.user_id = @user_id AND (@product_id::bigint=0 OR c.product_id = @product_id) ORDER BY c.id DESC;

-- name: AddItem :execrows
INSERT INTO cart_items(user_id,product_id,quantity) VALUES($1,$2,$3)
 ON CONFLICT(user_id,product_id) DO UPDATE SET quantity=cart_items.quantity+excluded.quantity,updated_at=now()
 WHERE cart_items.quantity <= sqlc.arg(stock)::integer - excluded.quantity;

-- name: UpdateItem :execrows
UPDATE cart_items SET quantity=$3,updated_at=now() WHERE user_id=$1 AND product_id=$2;

-- name: LockStock :one
SELECT quantity FROM products WHERE id=$1 FOR UPDATE;

-- name: RemoveItems :execrows
DELETE FROM cart_items WHERE user_id = @user_id AND id=ANY(@ids::bigint[]);
