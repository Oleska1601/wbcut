package cutter_test

import (
	"testing"
	"wbcut/internal/cutter"
	"wbcut/internal/parser"
)

func TestCutter_Cut(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		flags   *parser.Flags
		files   []string
		wantErr bool
	}{
		// Работа с stdin
		{
			name:    "stdin input with EOF",
			flags:   &parser.Flags{},
			files:   []string{}, // Пустой массив = stdin
			wantErr: false,
		},
		{
			name: "stdin input with non-EOF error",
			flags: &parser.Flags{
				FlagF: "invalid", // Флаги, которые вызовут ошибку в processLine
			},
			files:   []string{"./test/test1.txt"},
			wantErr: true, // Любая ошибка кроме EOF должна вернуться
		},
		// 1 файл
		{
			name:    "single file success",
			flags:   &parser.Flags{},
			files:   []string{"./test/test1.txt"},
			wantErr: false,
		},
		{
			name:    "single file process error",
			flags:   &parser.Flags{},
			files:   []string{"nonexistent.txt"}, // Файл которого нет
			wantErr: true,
		},
		// несколько файлов
		{
			name:    "multiple files success",
			flags:   &parser.Flags{},
			files:   []string{"./test/test1.txt", "./test/test2.txt"},
			wantErr: false,
		},
		{
			name:    "multiple files first fails",
			flags:   &parser.Flags{},
			files:   []string{"nonexistent.txt", "./test/test2.txt"}, // Первый файл вызывает ошибку
			wantErr: true,
		},
		{
			name:    "multiple files second fails",
			flags:   &parser.Flags{},
			files:   []string{"./test/test1.txt", "nonexistent.txt"}, // Второй файл вызывает ошибку
			wantErr: true,
		},
		// граничные случаи
		{
			name:    "nil files slice",
			flags:   &parser.Flags{},
			files:   nil, // nil вместо пустого slice
			wantErr: false,
		},
		{
			name:    "empty filename in multiple files",
			flags:   &parser.Flags{},
			files:   []string{"./test/test1.txt", "", "./test/test3.txt"}, // Пустое имя файла
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := cutter.New(tt.flags, tt.files)
			gotErr := c.Cut()
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Cut() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Cut() succeeded unexpectedly")
			}
		})
	}
}
