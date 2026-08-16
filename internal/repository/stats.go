package repository

import (
	"context"

	"mini-crm-api/internal/model"
)

func (r *Repository) StageCounts(ctx context.Context, ownerID *int64) ([]model.StageCount, error) {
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
	return counts, rows.Err()
}
