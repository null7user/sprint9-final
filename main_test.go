package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	data := generateRandomElements(0)
	if len(data) != 0 {
		t.Errorf("expected empty slice, got %v", data)
	}

	data = generateRandomElements(10)
	if len(data) != 10 {
		t.Errorf("expected length 10, got %d", len(data))
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"one element", []int{5}, 5},
		{"multiple elements", []int{1, 3, 2, 10, 4}, 10},
		{"all equal", []int{7, 7, 7}, 7},
		{"descending", []int{9, 8, 7, 6}, 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"one element", []int{5}, 5},
		{"multiple elements", []int{1, 3, 2, 10, 4}, 10},
		{"large slice", []int{5, 1, 9, 3, 7, 20, 4, 6}, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
