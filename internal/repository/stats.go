package repository

import (
	"context"
	"strconv"

	"mini-crm-api/internal/model"
)

func (r *Repository) StageCounts(ctx context.Context, ownerID *int64) ([]model.StageCount, error) {
	key := ownerKey(ownerID)
	if counts, ok := r.statsCache.get(key); ok {
		return counts, nil
	}

	const query = `
		SELECT s.id, s.code, s.name, COUNT(c.id)::bigint
		FROM stages s
		LEFT JOIN customers c
			ON c.stage_id = s.id
			AND ($1::bigint IS NULL OR c.owner_id = $1)
		GROUP BY s.id, s.code, s.name, s.sort_order
		ORDER BY s.sort_order`

	rows, err := r.db.QueryContext(ctx, query, nullInt64(ownerID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make([]model.StageCount, 0)
	for rows.Next() {
		var count model.StageCount
		if err := rows.Scan(&count.StageID, &count.StageCode, &count.StageName, &count.Count); err != nil {
			return nil, err
		}
		counts = append(counts, count)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	r.statsCache.set(key, counts)
	return counts, nil
}

func ownerKey(ownerID *int64) string {
	if ownerID == nil {
		return "all"
	}
	return strconv.FormatInt(*ownerID, 10)
}
