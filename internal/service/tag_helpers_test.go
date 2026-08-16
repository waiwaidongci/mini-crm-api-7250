package service

import (
	"reflect"
	"testing"
)

func TestNormalizeTagIDsDoesNotAliasCallerSlice(t *testing.T) {
	input := []int64{3, 1, 2, 1}
	wantInput := []int64{3, 1, 2, 1}
	wantResult := []int64{1, 2, 3}

	result := normalizeTagIDs(input)
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("input was mutated: got %v, want %v", input, wantInput)
	}
	if !reflect.DeepEqual(result, wantResult) {
		t.Fatalf("normalizeTagIDs() = %v, want %v", result, wantResult)
	}

	result[0] = 99
	if input[0] == 99 {
		t.Fatal("result shares backing array with input")
	}
}
