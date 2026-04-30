WITH filtered AS (
    SELECT amount
    FROM items
    WHERE occurred_at >= $1 AND occurred_at < $2
      AND ($3 = '' OR type = $3)
      AND ($4 = '' OR category = $4)
),
ranked AS (
    SELECT amount,
           ROW_NUMBER() OVER (ORDER BY amount) AS rn,
           COUNT(*)     OVER ()                AS cnt
    FROM filtered
)
SELECT
    COALESCE((SELECT SUM(amount) FROM filtered), 0)                                   AS total,
    COALESCE((SELECT AVG(amount) FROM filtered), 0)                                   AS average,
    (SELECT COUNT(*) FROM filtered)                                                   AS cnt,
    COALESCE((SELECT AVG(amount) FROM ranked WHERE rn IN ((cnt + 1) / 2, (cnt + 2) / 2)), 0) AS median,
    COALESCE((SELECT amount FROM ranked WHERE rn = CEIL(0.9 * cnt) LIMIT 1), 0)        AS p90
