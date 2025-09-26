package cutter

import (
	"reflect"
	"testing"
)

func Test_parseFlagFSingleValidNumber(t *testing.T) {
	tests := []struct {
		name    string
		flagF   string
		want    []FlagF
		wantErr bool
	}{
		// 1. Валидные одиночные числа
		{
			name:  "single valid number 1",
			flagF: "1",
			want:  []FlagF{{RangeType, 0, 0}},
		},
		{
			name:  "single valid number 5",
			flagF: "5",
			want:  []FlagF{{RangeType, 4, 4}},
		},
		{
			name:  "single valid number 10",
			flagF: "10",
			want:  []FlagF{{RangeType, 9, 9}},
		},

		// 2. Невалидные одиночные числа
		{
			name:    "single invalid number 0",
			flagF:   "0",
			wantErr: true,
		},
		{
			name:    "single invalid number abc",
			flagF:   "abc",
			wantErr: true,
		},
		{
			name:    "single invalid number 1.5",
			flagF:   "1.5",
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
		})
	}
}

func Test_parseFlagFRange(t *testing.T) {
	tests := []struct {
		name    string
		flagF   string
		want    []FlagF
		wantErr bool
	}{
		// 3. Диапазоны с двумя числами (start-end)
		{
			name:  "range 1-3",
			flagF: "1-3",
			want:  []FlagF{{RangeType, 0, 2}},
		},
		{
			name:  "range 5-10",
			flagF: "5-10",
			want:  []FlagF{{RangeType, 4, 9}},
		},
		{
			name:  "range 3-3",
			flagF: "3-3",
			want:  []FlagF{{RangeType, 2, 2}},
		},

		// 4. Диапазоны где start > end
		{
			name:  "range start greater than end 5-3",
			flagF: "5-3",
			want:  []FlagF{{OpenEndType, 4, 0}},
		},
		{
			name:  "range start greater than end 10-1",
			flagF: "10-1",
			want:  []FlagF{{OpenEndType, 9, 0}},
		},

		// 5. Открытые диапазоны (с дефисом)
		{
			name:  "open range 5-",
			flagF: "5-",
			want:  []FlagF{{OpenEndType, 4, 0}},
		},
		{
			name:  "open range 1-",
			flagF: "1-",
			want:  []FlagF{{OpenEndType, 0, 0}},
		},

		// 6. Диапазоны с начала (с дефисом)
		{
			name:  "range from start -5",
			flagF: "-5",
			want:  []FlagF{{RangeType, 0, 4}},
		},
		{
			name:  "range from start -1",
			flagF: "-1",
			want:  []FlagF{{RangeType, 0, 0}},
		},

		{
			name:    "dash at start zero number",
			flagF:   "-0",
			wantErr: true, // "fields should be numbered from 1"
		},
		{
			name:    "dash at start invalid number",
			flagF:   "-abc",
			wantErr: true, // "invalid number '-abc'"
		},
		{
			name:    "dash at start empty after dash",
			flagF:   "-",
			wantErr: true, // "invalid number '-'"
		},
		{
			name:    "dash at start negative number",
			flagF:   "--5",
			wantErr: true, // "invalid number '--5'"
		},

		{
			name:    "dash at end zero number",
			flagF:   "0-",
			wantErr: true, // "fields should be numbered from 1"
		},
		{
			name:    "dash at end invalid number",
			flagF:   "abc-",
			wantErr: true, // "invalid number 'abc'"
		},
		{
			name:    "dash at end empty before dash",
			flagF:   "-", // Только дефис (попадает в другую ветку)
			wantErr: true,
		},
		{
			name:    "dash at end with spaces",
			flagF:   "5 -", // Если есть пробелы
			wantErr: true,
		},

		// 7. Невалидные диапазоны с двумя числами
		{
			name:    "invalid range 0-5",
			flagF:   "0-5",
			wantErr: true,
		},
		{
			name:    "invalid range 5-0",
			flagF:   "5-0",
			wantErr: true,
		},
		{
			name:    "invalid range abc-5",
			flagF:   "abc-5",
			wantErr: true,
		},
		{
			name:    "invalid range 5-def",
			flagF:   "5-def",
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
		})
	}

}

func Test_parseFlagFSpecialCases(t *testing.T) {
	tests := []struct {
		name    string
		flagF   string
		want    []FlagF
		wantErr bool
	}{
		// 8. Три числа в диапазоне (особая ветка)
		{
			name:    "three numbers range 1-2-3",
			flagF:   "1-2-3",
			wantErr: true,
		},
		{
			name:    "three numbers range 5-10-15",
			flagF:   "5-10-15",
			wantErr: true,
		},
		{
			name:    "invalid three numbers 0-5-10",
			flagF:   "0-5-10",
			wantErr: true,
		},
		{
			name:    "invalid three numbers abc-5-10",
			flagF:   "abc-5-10",
			wantErr: true,
		},
		{
			name:    "invalid three numbers 5-def-10",
			flagF:   "5-def-10",
			wantErr: true,
		},

		// 9. Множественные значения через запятую
		{
			name:  "multiple single numbers",
			flagF: "1,3,5",
			want: []FlagF{
				{RangeType, 0, 0},
				{RangeType, 2, 2},
				{RangeType, 4, 4},
			},
		},
		{
			name:  "multiple mixed ranges",
			flagF: "1-3,5-,10",
			want: []FlagF{
				{RangeType, 0, 2},
				{OpenEndType, 4, 0},
				{RangeType, 9, 9},
			},
		},
		{
			name:    "multiple with invalid in middle",
			flagF:   "1-3,abc,5",
			wantErr: true,
		},
		{
			name:    "multiple with zero in middle",
			flagF:   "1-3,0,5",
			wantErr: true,
		},

		// 10. Граничные значения
		{
			name:  "boundary min value",
			flagF: "1",
			want:  []FlagF{{RangeType, 0, 0}},
		},
		{
			name:  "boundary large number",
			flagF: "999",
			want:  []FlagF{{RangeType, 998, 998}},
		},
		{
			name:  "boundary large range",
			flagF: "1-999",
			want:  []FlagF{{RangeType, 0, 998}},
		},
		{
			name:  "boundary large reverse range",
			flagF: "999-1",
			want:  []FlagF{{OpenEndType, 998, 0}},
		},

		// 11. Специальные случаи
		{
			name:    "empty string",
			flagF:   "",
			wantErr: true,
		},
		{
			name:    "only comma",
			flagF:   ",",
			wantErr: true,
		},
		{
			name:    "empty element in middle",
			flagF:   "1,,3",
			wantErr: true,
		},
		{
			name:    "four numbers range",
			flagF:   "1-2-3-4",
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
		})
	}

}
