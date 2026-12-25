-- name: Product :one
SELECT product::jsonb FROM catalog WHERE id=$1;

-- name: Search :one
WITH filtered AS NOT MATERIALIZED (
 SELECT * FROM catalog WHERE strpos(lower(name),lower(@search::text))>0
 AND price BETWEEN @min_price::bigint AND @max_price::bigint
 AND (@category::bigint=0 OR category_id = @category)
 AND id <> @excluded::bigint AND rating >= @rating::real
)
SELECT (SELECT count(*) FROM filtered)::bigint AS total,
 coalesce(jsonb_agg(page.product),'[]'::jsonb)::jsonb AS products
FROM (
 SELECT product FROM filtered
 ORDER BY
   CASE WHEN @sort_key::text = 'price ASC' THEN price END ASC,
   CASE WHEN @sort_key::text = 'price DESC' THEN price END DESC,
   CASE WHEN @sort_key::text = 'sold ASC' THEN sold END ASC,
   CASE WHEN @sort_key::text = 'sold DESC' THEN sold END DESC,
   CASE WHEN @sort_key::text = 'view ASC' THEN view END ASC,
   CASE WHEN @sort_key::text = 'view DESC' THEN view END DESC,
   CASE WHEN @sort_key::text = 'created_at ASC' THEN created_at END ASC,
   CASE WHEN @sort_key::text = 'created_at DESC' THEN created_at END DESC, id
 LIMIT @page_limit::bigint OFFSET @page_offset::bigint
) page;
