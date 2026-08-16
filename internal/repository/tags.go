package repository

import (
	"context"

	"mini-crm-api/internal/model"
)

func (r *Repository) ListTags(ctx context.Context) ([]model.Tag, error) {
	const query = `SELECT id, name FROM tags ORDER BY id`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]model.Tag, 0)
	for rows.Next() {
		var tag model.Tag
		if err := rows.Scan(&tag.ID, &tag.Name); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func (r *Repository) CreateTag(ctx context.Context, name string) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `INSERT INTO tags (name) VALUES ($1) RETURNING id`, name).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) ListStages(ctx context.Context) ([]model.Stage, error) {
	const query = `SELECT id, code, name, sort_order FROM stages ORDER BY sort_order`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stages := make([]model.Stage, 0)
	for rows.Next() {
		var stage model.Stage
		if err := rows.Scan(&stage.ID, &stage.Code, &stage.Name, &stage.SortOrder); err != nil {
			return nil, err
		}
		stages = append(stages, stage)
	}
	return stages, rows.Err()
}
