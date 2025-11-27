package cutter_test

import (
	"testing"

	"github.com/Oleska1601/wbcut/internal/cutter"
	"github.com/Oleska1601/wbcut/internal/parser"
)

func TestCutter_Cut(t *testing.T) {
	tests := []struct {
		name      string
		flags     *parser.Flags
		inputLine string
		want      string
	}{
		// Сложные пересекающиеся диапазоны
		{
			name: "complex_overlapping_ranges_with_duplicates",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 3},
					{Start: 2, End: 5},
					{Start: 1, End: 1},
					{Start: 4, End: 6},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "a\tb\tc\td\te\tf\tg\th",
			want:      "a\tb\tc\td\te\tf\tg",
		},
		{
			name: "nested_ranges_with_gaps",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 6},
					{Start: 1, End: 3},
					{Start: 5, End: 5},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "a\tb\tc\td\te\tf\tg",
			want:      "a\tb\tc\td\te\tf\tg",
		},
		{
			name: "multiple_open_ended_ranges_intersection",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 1, End: -1},
					{Start: 3, End: -1},
					{Start: 0, End: 4},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "a\tb\tc\td\te\tf\tg",
			want:      "a\tb\tc\td\te\tf\tg",
		},

		// Комплексные комбинации диапазонов с разными стратегиями
		{
			name: "mixed_single_and_range_selections_reverse_order",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 5, End: 5},
					{Start: 2, End: 4},
					{Start: 0, End: 0},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "a\tb\tc\td\te\tf\tg",
			want:      "a\tc\td\te\tf",
		},
		{
			name: "overlapping_with_gaps_and_singles",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 1},
					{Start: 3, End: 3},
					{Start: 1, End: 4},
					{Start: 6, End: 6},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "a\tb\tc\td\te\tf\tg\th",
			want:      "a\tb\tc\td\te\tg",
		},

		// Сложные сценарии с флагом -s
		{
			name: "flag_s_with_complex_ranges_and_empty_fields",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 2},
					{Start: 4, End: -1},
				},
				FlagD: ",",
				FlagS: true,
			},
			inputLine: "field1,,field3,,field5,field6",
			want:      "field1,,field3,field5,field6",
		},
		{
			name: "flag_s_skip_with_partial_delimiter_only",
			flags: &parser.Flags{
				FlagF: []parser.Range{{Start: 0, End: -1}},
				FlagD: "|",
				FlagS: true,
			},
			inputLine: "start|middle|end",
			want:      "start|middle|end",
		},

		// Edge cases с экстремальными значениями
		{
			name: "very_large_range_beyond_actual_fields",
			flags: &parser.Flags{
				FlagF: []parser.Range{{Start: 0, End: 100}},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "a\tb\tc",
			want:      "a\tb\tc",
		},
		{
			name: "multiple_ranges_all_beyond_input",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 10, End: 15},
					{Start: 20, End: 25},
					{Start: 5, End: 5},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "a\tb\tc\td",
			want:      "",
		},
		{
			name: "mixed_valid_and_invalid_ranges",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 0},
					{Start: 8, End: 8},
					{Start: 2, End: 2},
					{Start: 9, End: 12},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "a\tb\tc\td",
			want:      "a\tc",
		},

		// Сложные разделители и специальные символы
		{
			name: "regex_special_chars_as_delimiter",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 1, End: 2},
					{Start: 4, End: 4},
				},
				FlagD: ".*",
				FlagS: false,
			},
			inputLine: "start.*middle1.*middle2.*skip.*end",
			want:      "middle1.*middle2.*end",
		},
		{
			name: "tab_delimiter_with_mixed_whitespace",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 0},
					{Start: 2, End: 2},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "  field1  \t\tfield2 with spaces\t  field3  ",
			want:      "  field1  \tfield2 with spaces",
		},

		// Комплексные реальные сценарии
		{
			name: "csv_processing_with_quotes_and_commas",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 0},
					{Start: 2, End: 3},
				},
				FlagD: ",",
				FlagS: true,
			},
			inputLine: `"Name, Inc",Age,"City, State",Country`,
			want:      `"Name,Age,"City`,
		},
		{
			name: "log_file_parsing_scenario",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 0},
					{Start: 2, End: 2},
					{Start: 5, End: -1},
				},
				FlagD: " ",
				FlagS: true,
			},
			inputLine: "2024-01-15 10:30:00 INFO com.example.Class user=john action=login result=success",
			want:      "2024-01-15 INFO action=login result=success",
		},
		{
			name: "path_processing_with_overlapping_segments",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 1},
					{Start: 3, End: 4},
					{Start: 1, End: 3},
				},
				FlagD: "/",
				FlagS: false,
			},
			inputLine: "home/user/projects/backend/src/main",
			want:      "home/user/projects/backend/src",
		},

		// Перформанс и stress тесты
		{
			name: "many_small_ranges",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 0}, {Start: 2, End: 2}, {Start: 4, End: 4},
					{Start: 6, End: 6}, {Start: 8, End: 8}, {Start: 10, End: 10},
					{Start: 12, End: 12}, {Start: 14, End: 14}, {Start: 16, End: 16},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "f0\tf1\tf2\tf3\tf4\tf5\tf6\tf7\tf8\tf9\tf10\tf11\tf12\tf13\tf14\tf15\tf16\tf17",
			want:      "f0\tf2\tf4\tf6\tf8\tf10\tf12\tf14\tf16",
		},
		{
			name: "large_range_with_small_overlaps",
			flags: &parser.Flags{
				FlagF: []parser.Range{
					{Start: 0, End: 50},
					{Start: 10, End: 10},
					{Start: 25, End: 25},
					{Start: 40, End: 40},
				},
				FlagD: "\t",
				FlagS: false,
			},
			inputLine: "a\tb\tc\td\te\tf\tg\th\ti\tj\tk\tl\tm",
			want:      "a\tb\tc\td\te\tf\tg\th\ti\tj\tk\tl\tm",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := cutter.New(tt.flags)
			got := c.Cut(tt.inputLine)

			if got != tt.want {
				t.Errorf("Cut() = %q, want %q", got, tt.want)
			}
		})
	}
}
