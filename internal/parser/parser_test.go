package parser

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	fixture, err := os.ReadFile("testdata/multiple_goroutines.log")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		input string
		want  *Log
	}{
		{
			name:  "multiple goroutines and frames",
			input: string(fixture),
			want: &Log{
				PanicMessage: "example panic",
				Goroutines: []Goroutine{
					{
						ID:    1,
						State: "running",
						Frames: []Frame{
							{
								Function: "main.main()",
								File:     "/workspace/example/main.go",
								Line:     10,
								RawLines: []string{
									"main.main()",
									"\t/workspace/example/main.go:10 +0x25",
								},
							},
						},
					},
					{
						ID:    7,
						State: "chan receive",
						Frames: []Frame{
							{
								Function: "example.com/panyx/worker.run()",
								File:     "/workspace/example/worker.go",
								Line:     24,
								RawLines: []string{
									"example.com/panyx/worker.run()",
									"\t/workspace/example/worker.go:24 +0x17",
								},
							},
							{
								Function: "created by main.main in goroutine 1",
								File:     "/workspace/example/main.go",
								Line:     8,
								RawLines: []string{
									"created by main.main in goroutine 1",
									"\t/workspace/example/main.go:8 +0x18",
								},
							},
						},
					},
				},
			},
		},
		{
			name: "malformed and incomplete input",
			input: "diagnostic before panic\n" +
				"panic: partial\n\n" +
				"goroutine 4 [running]:\n" +
				"not a stack frame\n" +
				"main.incomplete()\n" +
				"\tnot a source location\n" +
				"goroutine 9 [malformed\n",
			want: &Log{
				PanicMessage: "partial",
				UnknownLines: []string{"diagnostic before panic"},
				Goroutines: []Goroutine{
					{
						ID:    4,
						State: "running",
						UnknownLines: []string{
							"not a stack frame",
							"goroutine 9 [malformed",
						},
						Frames: []Frame{
							{
								Function: "main.incomplete()",
								RawLines: []string{
									"main.incomplete()",
									"\tnot a source location",
								},
							},
						},
					},
				},
			},
		},
		{
			name:  "empty input",
			input: "",
			want:  &Log{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParsePropagatesReaderError(t *testing.T) {
	readErr := errors.New("read failed")
	_, err := Parse(errorReader{err: readErr})
	if !errors.Is(err, readErr) {
		t.Fatalf("Parse() error = %v, want wrapped %v", err, readErr)
	}
}

type errorReader struct {
	err error
}

func (r errorReader) Read([]byte) (int, error) {
	return 0, r.err
}
