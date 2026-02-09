package main

import (
	"testing"
)

func TestMaximumElement(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Simple", []int{1, 5, 3, 9, 2}, 9},
		{"Negative", []int{-1, -5, -3}, 0},
		{"Empty", []int{}, 0},
		{"One element", []int{42}, 42},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := maximum(tt.input)
			if res != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, res)
			}
		})
	}
}

func TestMaxChunksMatchesSingle(t *testing.T) {
	data := generateRandomElements(1000)

	expected := maximum(data)
	actual := maxChunks(data)

	if expected != actual {
		t.Errorf("Test failed: expected %d, got %d", expected, actual)
	}
}
