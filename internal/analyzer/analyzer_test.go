package analyzer

import (
	"testing"

	"github.com/JacobBananalDev/panyx/internal/parser"
)

func TestClassifyPanicMessage(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    PanicKind
	}{
		{
			name:    "nil pointer dereference",
			message: "runtime error: invalid memory address or nil pointer dereference",
			want:    PanicKindNilPointer,
		},
		{
			name:    "index out of range with details",
			message: "runtime error: index out of range [2] with length 1",
			want:    PanicKindIndexOutOfRange,
		},
		{
			name:    "slice bounds out of range with details",
			message: "runtime error: slice bounds out of range [:3] with capacity 2",
			want:    PanicKindSliceBoundsOutOfRange,
		},
		{
			name:    "surrounding whitespace",
			message: "  runtime error: index out of range [0] with length 0  ",
			want:    PanicKindIndexOutOfRange,
		},
		{
			name:    "application panic",
			message: "example panic",
			want:    PanicKindUnknown,
		},
		{
			name:    "near match",
			message: "application reported an index out of range",
			want:    PanicKindUnknown,
		},
		{
			name:    "empty message",
			message: "",
			want:    PanicKindUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClassifyPanicMessage(tt.message); got != tt.want {
				t.Errorf("ClassifyPanicMessage(%q) = %q, want %q", tt.message, got, tt.want)
			}
		})
	}
}

func TestClassifyFrame(t *testing.T) {
	tests := []struct {
		name  string
		frame parser.Frame
		want  FrameKind
	}{
		{
			name:  "runtime function",
			frame: parser.Frame{Function: "runtime.gopanic()"},
			want:  FrameKindRuntime,
		},
		{
			name:  "runtime created by function",
			frame: parser.Frame{Function: "created by runtime.main in goroutine 1"},
			want:  FrameKindRuntime,
		},
		{
			name: "runtime source path",
			frame: parser.Frame{
				Function: "internal/panicwrap.doPanic()",
				File:     "/usr/local/go/src/runtime/panic.go",
			},
			want: FrameKindRuntime,
		},
		{
			name: "windows runtime source path",
			frame: parser.Frame{
				Function: "internal/panicwrap.doPanic()",
				File:     `C:\Go\src\runtime\panic.go`,
			},
			want: FrameKindRuntime,
		},
		{
			name:  "application function",
			frame: parser.Frame{Function: "example.com/app.handle()"},
			want:  FrameKindApplication,
		},
		{
			name:  "application created by function",
			frame: parser.Frame{Function: "created by example.com/app.start"},
			want:  FrameKindApplication,
		},
		{
			name:  "incomplete frame",
			frame: parser.Frame{File: "/workspace/app.go", Line: 12},
			want:  FrameKindUnknown,
		},
		{
			name:  "empty frame",
			frame: parser.Frame{},
			want:  FrameKindUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClassifyFrame(tt.frame); got != tt.want {
				t.Errorf("ClassifyFrame(%#v) = %q, want %q", tt.frame, got, tt.want)
			}
		})
	}
}

func TestFindCandidateLocation(t *testing.T) {
	tests := []struct {
		name      string
		log       *parser.Log
		want      CandidateLocation
		wantFound bool
	}{
		{
			name: "first application frame after runtime frame",
			log: &parser.Log{
				Goroutines: []parser.Goroutine{
					{
						ID: 7,
						Frames: []parser.Frame{
							{Function: "runtime.gopanic()", File: "/usr/local/go/src/runtime/panic.go", Line: 123},
							{Function: "example.com/app.run()", File: "/workspace/app/run.go", Line: 42},
							{Function: "example.com/app.main()", File: "/workspace/app/main.go", Line: 10},
						},
					},
				},
			},
			want:      CandidateLocation{GoroutineID: 7, Function: "example.com/app.run()", File: "/workspace/app/run.go", Line: 42},
			wantFound: true,
		},
		{
			name: "skip goroutine creation frame",
			log: &parser.Log{
				Goroutines: []parser.Goroutine{
					{
						ID: 4,
						Frames: []parser.Frame{
							{Function: "created by example.com/app.start", File: "/workspace/app/start.go", Line: 8},
							{Function: "example.com/app.work()", File: "/workspace/app/work.go", Line: 21},
						},
					},
				},
			},
			want:      CandidateLocation{GoroutineID: 4, Function: "example.com/app.work()", File: "/workspace/app/work.go", Line: 21},
			wantFound: true,
		},
		{
			name: "retain function when source location is incomplete",
			log: &parser.Log{
				Goroutines: []parser.Goroutine{
					{ID: 2, Frames: []parser.Frame{{Function: "example.com/app.fail()"}}},
				},
			},
			want:      CandidateLocation{GoroutineID: 2, Function: "example.com/app.fail()"},
			wantFound: true,
		},
		{
			name: "runtime frames only",
			log: &parser.Log{
				Goroutines: []parser.Goroutine{
					{ID: 1, Frames: []parser.Frame{{Function: "runtime.gopanic()"}}},
				},
			},
		},
		{
			name: "do not fall back to another goroutine",
			log: &parser.Log{
				Goroutines: []parser.Goroutine{
					{ID: 1, Frames: []parser.Frame{{Function: "runtime.gopanic()"}}},
					{ID: 2, Frames: []parser.Frame{{Function: "example.com/app.worker()"}}},
				},
			},
		},
		{
			name: "no goroutines",
			log:  &parser.Log{},
		},
		{
			name: "nil log",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotFound := FindCandidateLocation(tt.log)
			if gotFound != tt.wantFound {
				t.Fatalf("FindCandidateLocation() found = %t, want %t", gotFound, tt.wantFound)
			}
			if gotFound && got != tt.want {
				t.Errorf("FindCandidateLocation() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestAnalyze(t *testing.T) {
	log := parser.Log{
		PanicMessage: "runtime error: index out of range [2] with length 1",
		Goroutines: []parser.Goroutine{
			{
				ID:    7,
				State: "running",
				Frames: []parser.Frame{
					{Function: "runtime.gopanic()", File: "/usr/local/go/src/runtime/panic.go", Line: 123},
					{Function: "example.com/app.run()", File: "/workspace/app/run.go", Line: 42},
					{File: "/workspace/app/unknown.go"},
				},
			},
			{
				ID:    9,
				State: "chan receive",
				Frames: []parser.Frame{
					{Function: "example.com/app.worker()", File: "/workspace/app/worker.go", Line: 18},
				},
			},
		},
	}

	got := Analyze(log)
	if got.PanicMessage != log.PanicMessage {
		t.Errorf("PanicMessage = %q, want %q", got.PanicMessage, log.PanicMessage)
	}
	if got.PanicKind != PanicKindIndexOutOfRange {
		t.Errorf("PanicKind = %q, want %q", got.PanicKind, PanicKindIndexOutOfRange)
	}
	if got.Candidate == nil {
		t.Fatal("Candidate = nil, want candidate location")
	}
	wantCandidate := CandidateLocation{
		GoroutineID: 7,
		Function:    "example.com/app.run()",
		File:        "/workspace/app/run.go",
		Line:        42,
	}
	if *got.Candidate != wantCandidate {
		t.Errorf("Candidate = %#v, want %#v", *got.Candidate, wantCandidate)
	}

	wantTotalCounts := FrameCounts{Total: 4, Application: 2, Runtime: 1, Unknown: 1}
	if got.FrameCounts != wantTotalCounts {
		t.Errorf("FrameCounts = %#v, want %#v", got.FrameCounts, wantTotalCounts)
	}
	if len(got.Goroutines) != 2 {
		t.Fatalf("len(Goroutines) = %d, want 2", len(got.Goroutines))
	}

	wantFirstCounts := FrameCounts{Total: 3, Application: 1, Runtime: 1, Unknown: 1}
	if got.Goroutines[0].FrameCounts != wantFirstCounts {
		t.Errorf("first goroutine FrameCounts = %#v, want %#v", got.Goroutines[0].FrameCounts, wantFirstCounts)
	}
	if got.Goroutines[0].Frames[0].Kind != FrameKindRuntime {
		t.Errorf("first frame Kind = %q, want %q", got.Goroutines[0].Frames[0].Kind, FrameKindRuntime)
	}
	if got.Goroutines[0].Frames[2].Kind != FrameKindUnknown {
		t.Errorf("third frame Kind = %q, want %q", got.Goroutines[0].Frames[2].Kind, FrameKindUnknown)
	}
	if got.Goroutines[1].ID != 9 || got.Goroutines[1].State != "chan receive" {
		t.Errorf("second goroutine = %#v, want ID 9 and state chan receive", got.Goroutines[1])
	}
}

func TestAnalyzeIncompleteInput(t *testing.T) {
	got := Analyze(parser.Log{
		PanicMessage: "application panic",
		Goroutines: []parser.Goroutine{
			{ID: 3, State: "waiting", Frames: []parser.Frame{{}}},
		},
	})

	if got.PanicKind != PanicKindUnknown {
		t.Errorf("PanicKind = %q, want %q", got.PanicKind, PanicKindUnknown)
	}
	if got.Candidate != nil {
		t.Errorf("Candidate = %#v, want nil for incomplete frame", got.Candidate)
	}
	wantCounts := FrameCounts{Total: 1, Unknown: 1}
	if got.FrameCounts != wantCounts {
		t.Errorf("FrameCounts = %#v, want %#v", got.FrameCounts, wantCounts)
	}
	if len(got.Goroutines) != 1 || got.Goroutines[0].Frames[0].Kind != FrameKindUnknown {
		t.Errorf("Goroutines = %#v, want one goroutine with an unknown frame", got.Goroutines)
	}
}

func TestAnalyzeEmptyInput(t *testing.T) {
	got := Analyze(parser.Log{})

	if got.PanicKind != PanicKindUnknown {
		t.Errorf("PanicKind = %q, want %q", got.PanicKind, PanicKindUnknown)
	}
	if got.Candidate != nil {
		t.Errorf("Candidate = %#v, want nil", got.Candidate)
	}
	if len(got.Goroutines) != 0 || got.FrameCounts != (FrameCounts{}) {
		t.Errorf("empty analysis = %#v, want no goroutines or frames", got)
	}
}
