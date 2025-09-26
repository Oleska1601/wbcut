package cutter

import (
	"bufio"
	"strings"
	"testing"
	"wbcut/internal/parser"
)

func TestCutter_processLine(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		flags *parser.Flags
		files []string
		// Named input parameters for target function.
		reader  *bufio.Reader
		want    string
		wantErr bool
	}{
		{
			name:    "reader error",
			flags:   &parser.Flags{},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("")), // Пустой reader вызовет EOF
			want:    "",
			wantErr: true,
		},
		{
			name:    "no delimiter found without flagS",
			flags:   &parser.Flags{FlagD: ";"}, // Разделитель которого нет в строке
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("hello world\n")),
			want:    "hello world",
			wantErr: false,
		},
		{
			name:    "no delimiter found with flagS true",
			flags:   &parser.Flags{FlagD: ";", FlagS: true},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("hello world\n")),
			want:    "", // FlagS скрывает строки без разделителя
			wantErr: false,
		},
		{
			name:    "empty line without flagS",
			flags:   &parser.Flags{FlagD: ","},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("\n")),
			want:    "",
			wantErr: false,
		},
		{
			name:    "empty line with flagS true",
			flags:   &parser.Flags{FlagD: ",", FlagS: true},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("\n")),
			want:    "",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New(tt.flags, tt.files)
			got, gotErr := c.processLine(tt.reader)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("processLine() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("processLine() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("processLine() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCutter_processLineFlagF(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		flags *parser.Flags
		files []string
		// Named input parameters for target function.
		reader  *bufio.Reader
		want    string
		wantErr bool
	}{
		{
			name:    "invalid FlagF format",
			flags:   &parser.Flags{FlagD: ",", FlagF: "invalid-format"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a,b,c\n")),
			want:    "",
			wantErr: true, // Ошибка в parseFlagF
		},
		{
			name:    "FlagF with zero field number",
			flags:   &parser.Flags{FlagD: ",", FlagF: "0"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a,b,c\n")),
			want:    "",
			wantErr: true,
		},
		{
			name:    "single column selection",
			flags:   &parser.Flags{FlagD: ",", FlagF: "1"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a,b,c\n")),
			want:    "a", // Только первая колонка
			wantErr: false,
		},
		{
			name:    "multiple columns selection",
			flags:   &parser.Flags{FlagD: " ", FlagF: "1,3"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a b c d\n")),
			want:    "a c",
			wantErr: false,
		},
		{
			name:    "range columns selection",
			flags:   &parser.Flags{FlagD: "\t", FlagF: "1-3"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a\tb\tc\td\n")),
			want:    "a\tb\tc",
			wantErr: false,
		},
		{
			name:    "open end range selection",
			flags:   &parser.Flags{FlagD: ",", FlagF: "2-"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a,b,c,d\n")),
			want:    "b,c,d",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New(tt.flags, tt.files)
			got, gotErr := c.processLine(tt.reader)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("processLine() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("processLine() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("processLine() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCutter_processLineSpecialCases(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		flags *parser.Flags
		files []string
		// Named input parameters for target function.
		reader  *bufio.Reader
		want    string
		wantErr bool
	}{
		{
			name:    "custom delimiter",
			flags:   &parser.Flags{FlagD: "|", FlagF: "2"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a|b|c\n")),
			want:    "b",
			wantErr: false,
		},
		{
			name:    "tab delimiter",
			flags:   &parser.Flags{FlagD: "\t", FlagF: "1"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("col1\tcol2\tcol3\n")),
			want:    "col1",
			wantErr: false,
		},
		{
			name:    "multiple spaces as delimiter",
			flags:   &parser.Flags{FlagD: "  ", FlagF: "2"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a  b  c\n")),
			want:    "b",
			wantErr: false,
		},
		{
			name:    "empty fields with delimiter",
			flags:   &parser.Flags{FlagD: ",", FlagF: "1,3"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a,,c\n")), // Пустое поле в середине
			want:    "a,c",
			wantErr: false,
		},
		{
			name:    "delimiter at start and end",
			flags:   &parser.Flags{FlagD: ",", FlagF: "2"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader(",b,c,\n")),
			want:    "b",
			wantErr: false,
		},
		{
			name:    "only delimiter in line without flagS",
			flags:   &parser.Flags{FlagD: ",", FlagS: false},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader(",\n")),
			want:    ",", // Возвращает как есть
			wantErr: false,
		},
		{
			name:    "FlagS true with valid FlagF",
			flags:   &parser.Flags{FlagD: ",", FlagS: true, FlagF: "2"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a,b,c\n")),
			want:    "b", // FlagS не влияет когда есть разделитель
			wantErr: false,
		},
		{
			name:    "empty FlagF with delimiter found",
			flags:   &parser.Flags{FlagD: ",", FlagF: ""}, // Пустой FlagF
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a,b,c\n")),
			want:    "a,b,c", // Возвращает оригинальную строку
			wantErr: false,
		},
		{
			name:    "line with newline preserved",
			flags:   &parser.Flags{FlagD: ",", FlagF: "1"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a,b,c\n")),
			want:    "a",
			wantErr: false,
		},
		{
			name:    "line without newline",
			flags:   &parser.Flags{FlagD: ",", FlagF: "1"},
			files:   []string{},
			reader:  bufio.NewReader(strings.NewReader("a,b,c")), // Без \n
			want:    "a",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New(tt.flags, tt.files)
			got, gotErr := c.processLine(tt.reader)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("processLine() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("processLine() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("processLine() = %v, want %v", got, tt.want)
			}
		})
	}
}
