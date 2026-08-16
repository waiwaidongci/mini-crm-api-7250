package service

import "mini-crm-api/internal/model"

func NormalizeTagIDs(ids []int64) []int64 {
	return model.NormalizeInt64s(ids)
}
