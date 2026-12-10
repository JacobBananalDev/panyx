package report

import (
	"errors"
	"strings"
	"testing"

	"github.com/JacobBananalDev/panyx/internal/analyzer"
)

func TestWrite(t *testing.T) {
	analysis := analyzer.Analysis{
		PanicMessage: "runtime error: index out of range [2] with length 1",
		PanicKind:    analyzer.PanicKindIndexOutOfRange,
		Candidate: &analyzer.CandidateLocation{
			GoroutineID: 7,
			Function:    "example.com/app.run()",
			File:        "/workspace/app/run.go",
			Line:        42,
		},
		Goroutines: []analyzer.GoroutineSummary{
			{
				ID:          7,
				State:       "running",
				FrameCounts: analyzer.FrameCounts{Total: 3, Application: 1, Runtime: 1, Unknown: 1},
				Frames: []analyzer.FrameSummary{
					{Function: "runtime.gopanic()", File: "/usr/local/go/src/runtime/panic.go", Line: 123, Kind: analyzer.FrameKindRuntime},
					{Function: "example.com/app.run()", File: "/workspace/app/run.go", Line: 42, Kind: analyzer.FrameKindApplication},
					{Kind: analyzer.FrameKindUnknown},
				},
			},
			{
				ID:          9,
				State:       "chan receive",
				FrameCounts: analyzer.FrameCounts{Total: 1, Application: 1},
				Frames: []analyzer.FrameSummary{
					{Function: "example.com/app.worker()", File: "/workspace/app/worker.go", Line: 18, Kind: analyzer.FrameKindApplication},
				},
			},
		},
		FrameCounts: analyzer.FrameCounts{Total: 4, Application: 2, Runtime: 1, Unknown: 1},
	}

	var output strings.Builder
	if err := Write(&output, analysis); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	want := `PANYX panic analysis

Panic message: runtime error: index out of range [2] with length 1
Panic classification: index out of range (message pattern)
Likely failure location (heuristic candidate): example.com/app.run() at /workspace/app/run.go:42

Summary: 2 goroutines; 4 frames (2 application candidates, 1 runtime frame, 1 unknown frame)

Goroutine 7 [running]: 3 frames (1 application candidate, 1 runtime frame, 1 unknown frame)
  [runtime] runtime.gopanic()
    /usr/local/go/src/runtime/panic.go:123
  [application candidate] example.com/app.run()
    /workspace/app/run.go:42
  [unknown] <function unavailable>

Goroutine 9 [chan receive]: 1 frame (1 application candidate, 0 runtime frames, 0 unknown frames)
  [application candidate] example.com/app.worker()
    /workspace/app/worker.go:18
`
	if got := output.String(); got != want {
		t.Errorf("Write() output mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteIncompleteAnalysis(t *testing.T) {
	var output strings.Builder
	err := Write(&output, analyzer.Analysis{
		PanicKind: analyzer.PanicKindUnknown,
		Goroutines: []analyzer.GoroutineSummary{
			{
				ID:          2,
				State:       "running",
				FrameCounts: analyzer.FrameCounts{Total: 1, Unknown: 1},
				Frames:      []analyzer.FrameSummary{{Kind: analyzer.FrameKindUnknown}},
			},
		},
		FrameCounts: analyzer.FrameCounts{Total: 1, Unknown: 1},
	})
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	for _, want := range []string{
		"Panic message: (not found)",
		"Panic classification: unclassified",
		"Likely failure location: unavailable",
		"[unknown] <function unavailable>",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("output = %q, want it to contain %q", output.String(), want)
		}
	}
}

func TestWritePropagatesWriterError(t *testing.T) {
	writeErr := errors.New("write failed")
	err := Write(errorWriter{err: writeErr}, analyzer.Analysis{})
	if !errors.Is(err, writeErr) {
		t.Fatalf("Write() error = %v, want wrapped %v", err, writeErr)
	}
}

type errorWriter struct {
	err error
}

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}
