package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "zero size",
			size: 0,
			want: 0,
		},
		{
			name: "negative size",
			size: -5,
			want: 0,
		},
		{
			name: "positive size",
			size: 10,
			want: 10,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := generateRandomElements(test.size)

			if len(result) != test.want {
				t.Fatalf("expected length %d, got %d", test.want, len(result))
			}

			for _, value := range result {
				if value <= 0 {
					t.Fatalf("expected positive number, got %d", value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "one element",
			data: []int{7},
			want: 7,
		},
		{
			name: "several elements",
			data: []int{1, 5, 3, 9, 2},
			want: 9,
		},
		{
			name: "all equal",
			data: []int{4, 4, 4, 4},
			want: 4,
		},
		{
			name: "sorted ascending",
			data: []int{1, 2, 3, 4, 5},
			want: 5,
		},
		{
			name: "sorted descending",
			data: []int{9, 7, 5, 3, 1},
			want: 9,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := maximum(test.data)
			if result != test.want {
				t.Fatalf("expected %d, got %d", test.want, result)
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
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "one element",
			data: []int{11},
			want: 11,
		},
		{
			name: "less than chunks",
			data: []int{3, 8, 2, 6},
			want: 8,
		},
		{
			name: "exact chunks",
			data: []int{1, 7, 2, 9, 3, 4, 8, 5},
			want: 9,
		},
		{
			name: "more than chunks",
			data: []int{1, 12, 5, 3, 18, 7, 2, 20, 6, 4, 9},
			want: 20,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := maxChunks(test.data)
			if result != test.want {
				t.Fatalf("expected %d, got %d", test.want, result)
			}
		})
	}
}
