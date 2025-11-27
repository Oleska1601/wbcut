package parser

import (
	"reflect"
	"testing"
)

func Test_parseFlagF(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		flagF   string // input parameter for target function
		want    []Range
		wantErr bool
	}{
		// Базовые одиночные поля
		{
			name:    "single_field",
			flagF:   "1",
			want:    []Range{{Start: 0, End: 0}},
			wantErr: false,
		},
		{
			name:    "multiple_single_fields",
			flagF:   "1,3,5",
			want:    []Range{{Start: 0, End: 0}, {Start: 2, End: 2}, {Start: 4, End: 4}},
			wantErr: false,
		},
		{
			name:    "fields_in_reverse_order",
			flagF:   "5,3,1",
			want:    []Range{{Start: 4, End: 4}, {Start: 2, End: 2}, {Start: 0, End: 0}},
			wantErr: false,
		},

		// Простые диапазоны
		{
			name:    "simple_range",
			flagF:   "1-3",
			want:    []Range{{Start: 0, End: 2}},
			wantErr: false,
		},
		{
			name:    "range_with_single_fields",
			flagF:   "1,3-5,7",
			want:    []Range{{Start: 0, End: 0}, {Start: 2, End: 4}, {Start: 6, End: 6}},
			wantErr: false,
		},
		{
			name:    "multiple_ranges",
			flagF:   "1-3,5-7",
			want:    []Range{{Start: 0, End: 2}, {Start: 4, End: 6}},
			wantErr: false,
		},

		// Открытые диапазоны
		{
			name:    "open_ended_range_from_start",
			flagF:   "-3",
			want:    []Range{{Start: 0, End: 2}},
			wantErr: false,
		},
		{
			name:    "open_ended_range_to_end",
			flagF:   "3-",
			want:    []Range{{Start: 2, End: -1}},
			wantErr: false,
		},
		{
			name:    "mixed_open_ended_ranges",
			flagF:   "-2,4-",
			want:    []Range{{Start: 0, End: 1}, {Start: 3, End: -1}},
			wantErr: false,
		},

		// Сложные комбинации
		{
			name:    "complex_combination",
			flagF:   "1,3-5,7,9-",
			want:    []Range{{Start: 0, End: 0}, {Start: 2, End: 4}, {Start: 6, End: 6}, {Start: 8, End: -1}},
			wantErr: false,
		},
		{
			name:    "overlapping_ranges_specification",
			flagF:   "1-3,2-4,5",
			want:    []Range{{Start: 0, End: 2}, {Start: 1, End: 3}, {Start: 4, End: 4}},
			wantErr: false,
		},
		{
			name:    "duplicate_fields",
			flagF:   "1,2,1,3,2",
			want:    []Range{{Start: 0, End: 0}, {Start: 1, End: 1}, {Start: 0, End: 0}, {Start: 2, End: 2}, {Start: 1, End: 1}},
			wantErr: false,
		},

		// Граничные случаи
		{
			name:    "single_field_max_value",
			flagF:   "999",
			want:    []Range{{Start: 998, End: 998}},
			wantErr: false,
		},
		{
			name:    "large_range",
			flagF:   "1-100",
			want:    []Range{{Start: 0, End: 99}},
			wantErr: false,
		},
		{
			name:    "range_with_same_start_end",
			flagF:   "5-5",
			want:    []Range{{Start: 4, End: 4}},
			wantErr: false,
		},

		// С пробелами
		{
			name:    "with_spaces",
			flagF:   " 1 , 3 - 5 , 7 ",
			want:    []Range{{Start: 0, End: 0}, {Start: 2, End: 4}, {Start: 6, End: 6}},
			wantErr: false,
		},
		{
			name:    "multiple_spaces",
			flagF:   "1,  3-5,  7",
			want:    []Range{{Start: 0, End: 0}, {Start: 2, End: 4}, {Start: 6, End: 6}},
			wantErr: false,
		},

		// Ошибочные случаи
		{
			name:    "zero_field",
			flagF:   "0",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "negative_range_start",
			flagF:   "-5-10",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid_range_format",
			flagF:   "1-3-5",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty_string",
			flagF:   "",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "only_commas",
			flagF:   ",,,",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid_character",
			flagF:   "1,a,3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "range_start_greater_than_end",
			flagF:   "5-3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid_open_range",
			flagF:   "-",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty_range_part",
			flagF:   "1,,3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "range_with_negative_end",
			flagF:   "1--3",
			want:    nil,
			wantErr: true,
		},

		// Специальные случаи парсинга
		{
			name:    "only_dash",
			flagF:   "-",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "dash_at_start_and_end",
			flagF:   "-1-",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "multiple_dashes",
			flagF:   "1--3",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "whitespace_only",
			flagF:   "   ",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "tab_character",
			flagF:   "1\t3",
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := parseFlagF(tt.flagF)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("parseFlagF() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("parseFlagF() succeeded unexpectedly")
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseFlagF() = %v, want %v", got, tt.want)
			}

			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("parseFlagF()[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}
