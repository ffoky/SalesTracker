UPDATE items
SET type = $2, amount = $3, category = $4, occurred_at = $5, note = $6
WHERE id = $1
