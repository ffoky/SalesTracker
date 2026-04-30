SELECT id, type, amount, category, occurred_at, note, created_at
FROM items
WHERE occurred_at >= $1
  AND occurred_at < $2
  AND ($3 = '' OR type = $3)
  AND ($4 = '' OR category = $4)
