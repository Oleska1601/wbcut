package cutter

import (
	"reflect"
	"testing"
)

func Test_processColumns(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		words []string
		parts []FlagF
		want  []string
	}{
		//base range
		{
			name:  "single range within bounds",
			words: []string{"a", "b", "c", "d"},
			parts: []FlagF{{RangeType, 1, 2}},
			want:  []string{"b", "c"},
		},
		{
			name:  "range exceeding word bounds",
			words: []string{"a", "b", "c"},
			parts: []FlagF{{RangeType, 1, 5}}, // end > len(words)
			want:  []string{"b", "c"},
		},
		//open end
		{
			name:  "open end within bounds",
			words: []string{"a", "b", "c", "d"},
			parts: []FlagF{{OpenEndType, 1, 0}},
			want:  []string{"b", "c", "d"},
		},
		{
			name:  "open end from start",
			words: []string{"a", "b", "c"},
			parts: []FlagF{{OpenEndType, 0, 0}},
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "open end from out of bounds start",
			words: []string{"a", "b"},
			parts: []FlagF{{OpenEndType, 5, 0}}, // start >= len(words)
			want:  nil,
		},
		//overlapping
		{
			name:  "overlapping ranges",
			words: []string{"a", "b", "c", "d", "e"},
			parts: []FlagF{
				{RangeType, 1, 3},
				{RangeType, 2, 4}, // Пересекается с первым
			},
			want: []string{"b", "c", "d", "e"},
		},
		{
			name:  "overlapping open end and range",
			words: []string{"a", "b", "c", "d"},
			parts: []FlagF{
				{OpenEndType, 1, 0},
				{RangeType, 2, 3}, // Уже включено в open end
			},
			want: []string{"b", "c", "d"},
		},
		{
			name:  "multiple non-overlapping ranges",
			words: []string{"a", "b", "c", "d", "e"},
			parts: []FlagF{
				{RangeType, 0, 0},
				{RangeType, 2, 3},
				{RangeType, 4, 4},
			},
			want: []string{"a", "c", "d", "e"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := processColumns(tt.words, tt.parts)
			// TODO: update the condition below to compare got with tt.want.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("processColumns() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_processColumnsSpecialCases(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		words []string
		parts []FlagF
		want  []string
	}{
		{
			name:  "empty words slice",
			words: []string{},
			parts: []FlagF{{RangeType, 0, 2}},
			want:  nil,
		},
		{
			name:  "empty parts slice",
			words: []string{"a", "b", "c"},
			parts: []FlagF{},
			want:  nil,
		},
		{
			name:  "range with start > end",
			words: []string{"a", "b", "c"},
			parts: []FlagF{{RangeType, 2, 0}}, // start > end
			want:  nil,                        // Не выполнится ни одной итерации
		},
		{
			name:  "mixed types complex scenario",
			words: []string{"a", "b", "c", "d", "e", "f"},
			parts: []FlagF{
				{OpenEndType, 1, 0}, // b, c, d, e, f
				{RangeType, 0, 0},   // a (не пересекается)
				{RangeType, 3, 4},   // d, e (уже включены)
			},
			want: []string{"a", "b", "c", "d", "e", "f"},
		},
		{
			name:  "all columns selected",
			words: []string{"a", "b", "c"},
			parts: []FlagF{{OpenEndType, 0, 0}},
			want:  []string{"a", "b", "c"},
		},
		{
			name:  "no columns selected",
			words: []string{"a", "b", "c"},
			parts: []FlagF{{RangeType, 5, 10}}, // Все индексы вне bounds
			want:  nil,
		},
		{
			name:  "order matters with overlaps",
			words: []string{"a", "b", "c", "d"},
			parts: []FlagF{
				{RangeType, 2, 3},   // Сначала выбираем c, d
				{OpenEndType, 1, 0}, // Потом b, c, d (c и d уже использованы)
			},
			want: []string{"b", "c", "d"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := processColumns(tt.words, tt.parts)
			// TODO: update the condition below to compare got with tt.want.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("processColumns() = %v, want %v", got, tt.want)
			}
		})
	}
}
