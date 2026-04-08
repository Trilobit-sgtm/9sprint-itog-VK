package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("normal size", func(t *testing.T) {
		size := 100
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("expected length %d, got %d", size, len(result))
		}
		for _, v := range result {
			if v < 1 || v > 1_000_000 {
				t.Errorf("value %d out of range [1, 1000000]", v)
			}
		}
	})

	t.Run("zero size", func(t *testing.T) {
		result := generateRandomElements(0)
		if len(result) != 0 {
			t.Errorf("expected empty slice for size 0, got length %d", len(result))
		}
	})

	t.Run("negative size", func(t *testing.T) {
		result := generateRandomElements(-5)
		if len(result) != 0 {
			t.Errorf("expected empty slice for negative size, got length %d", len(result))
		}
	})

	t.Run("single element", func(t *testing.T) {
		result := generateRandomElements(1)
		if len(result) != 1 {
			t.Errorf("expected length 1, got %d", len(result))
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("normal slice", func(t *testing.T) {
		data := []int{3, 1, 4, 1, 5, 9, 2, 6}
		result := maximum(data)
		if result != 9 {
			t.Errorf("expected 9, got %d", result)
		}
	})

	t.Run("single element", func(t *testing.T) {
		data := []int{42}
		result := maximum(data)
		if result != 42 {
			t.Errorf("expected 42, got %d", result)
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		data := []int{}
		result := maximum(data)
		if result != 0 {
			t.Errorf("expected 0 for empty slice, got %d", result)
		}
	})

	t.Run("all same values", func(t *testing.T) {
		data := []int{5, 5, 5, 5}
		result := maximum(data)
		if result != 5 {
			t.Errorf("expected 5, got %d", result)
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		var data []int
		result := maximum(data)
		if result != 0 {
			t.Errorf("expected 0 for nil slice, got %d", result)
		}
	})

	t.Run("one element max", func(t *testing.T) {
		data := []int{1, 2, 3}
		result := maximum(data)
		if result != 3 {
			t.Errorf("expected 3, got %d", result)
		}
	})
}
