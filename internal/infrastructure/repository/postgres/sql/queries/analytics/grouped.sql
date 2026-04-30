WITH filtered AS (
    SELECT %s AS label, amount
    FROM items
    WHERE occurred_at >= $1 AND occurred_at < $2
      AND ($3 = '' OR type = $3)
      AND ($4 = '' OR category = $4)
),
ranked AS (
    SELECT label, amount,
           ROW_NUMBER() OVER (PARTITION BY label ORDER BY amount) AS rn,
           COUNT(*)     OVER (PARTITION BY label)                 AS cnt
    FROM filtered
),
aggregates AS (
    SELECT label, SUM(amount) AS total, AVG(amount) AS average, COUNT(*) AS cnt
    FROM filtered
    GROUP BY label
),
medians AS (
    SELECT label, AVG(amount) AS median
    FROM ranked
    WHERE rn IN ((cnt + 1) / 2, (cnt + 2) / 2)
    GROUP BY label
),
percentiles AS (
    SELECT label, amount AS p90
    FROM ranked
    WHERE rn = CEIL(0.9 * cnt)
)
SELECT
    a.label,
    a.total,
    a.average,
    a.cnt,
    COALESCE(m.median, 0) AS median,
    COALESCE(p.p90, 0)    AS p90
FROM aggregates a
LEFT JOIN medians     m ON m.label = a.label
LEFT JOIN percentiles p ON p.label = a.label
ORDER BY a.label
