package cutter

import(
	"testing"
	"wbcut/internal/parser"
)

func TestCutter_processFile(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		flags *parser.Flags
		files []string
		// Named input parameters for target function.
		filename string
		want     []string
		wantErr  bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New(tt.flags, tt.files)
			got, gotErr := c.processFile(tt.filename)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("processFile() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("processFile() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("processFile() = %v, want %v", got, tt.want)
			}
		})
	}
}
