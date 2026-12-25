-- name: Categories :one
SELECT coalesce(jsonb_agg(to_jsonb(c) || jsonb_build_object('subcategories',
 coalesce((SELECT jsonb_agg(s ORDER BY s.id) FROM subcategories s WHERE s.category_id=c.id),'[]'::jsonb))
 ORDER BY c.id),'[]'::jsonb)::jsonb AS categories FROM categories c;
