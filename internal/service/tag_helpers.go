package service

import "slices"

func normalizeTagIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		duplicate := false
		for _, existing := range result {
			if existing == id {
				duplicate = true
				break
			}
		}
		if !duplicate {
			result = append(result, id)
		}
	}
	slices.Sort(result)
	return result
}
