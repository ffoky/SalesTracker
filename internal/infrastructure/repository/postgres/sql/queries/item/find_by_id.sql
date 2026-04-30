SELECT id, type, amount, category, occurred_at, note, created_at
FROM items
WHERE id = $1
