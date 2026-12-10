package analyzer

import (
	"strings"

	"github.com/JacobBananalDev/panyx/internal/parser"
)

// ClassifyPanicMessage identifies common Go runtime panic-message patterns.
// The classification describes the message and does not establish a root cause.
func ClassifyPanicMessage(message string) PanicKind {
	message = strings.TrimSpace(message)

	switch {
	case strings.HasPrefix(message, "runtime error: invalid memory address or nil pointer dereference"):
		return PanicKindNilPointer
	case strings.HasPrefix(message, "runtime error: index out of range"):
		return PanicKindIndexOutOfRange
	case strings.HasPrefix(message, "runtime error: slice bounds out of range"):
		return PanicKindSliceBoundsOutOfRange
	default:
		return PanicKindUnknown
	}
}

// ClassifyFrame distinguishes Go runtime frames from candidate application
// frames. Non-runtime frames are candidates; they may also belong to a library.
func ClassifyFrame(frame parser.Frame) FrameKind {
	function := strings.TrimSpace(frame.Function)
	function = strings.TrimPrefix(function, "created by ")
	if strings.HasPrefix(function, "runtime.") || isRuntimeSourcePath(frame.File) {
		return FrameKindRuntime
	}
	if function != "" {
		return FrameKindApplication
	}
	return FrameKindUnknown
}

func isRuntimeSourcePath(file string) bool {
	file = strings.ReplaceAll(strings.TrimSpace(file), `\`, "/")
	return strings.Contains(file, "/src/runtime/") || strings.HasPrefix(file, "src/runtime/")
}

// FindCandidateLocation returns the first application candidate in the first
// goroutine, which is normally the panicking goroutine in a Go panic dump.
// It returns false when the input has no usable application frame.
func FindCandidateLocation(log *parser.Log) (CandidateLocation, bool) {
	if log == nil || len(log.Goroutines) == 0 {
		return CandidateLocation{}, false
	}

	goroutine := log.Goroutines[0]
	for _, frame := range goroutine.Frames {
		if strings.HasPrefix(strings.TrimSpace(frame.Function), "created by ") {
			continue
		}
		if ClassifyFrame(frame) != FrameKindApplication {
			continue
		}

		return CandidateLocation{
			GoroutineID: goroutine.ID,
			Function:    strings.TrimSpace(frame.Function),
			File:        frame.File,
			Line:        frame.Line,
		}, true
	}

	return CandidateLocation{}, false
}

// Analyze builds a deterministic summary without formatting or writing output.
func Analyze(log parser.Log) Analysis {
	analysis := Analysis{
		PanicMessage: log.PanicMessage,
		PanicKind:    ClassifyPanicMessage(log.PanicMessage),
		Goroutines:   make([]GoroutineSummary, 0, len(log.Goroutines)),
	}

	for _, goroutine := range log.Goroutines {
		summary := GoroutineSummary{
			ID:          goroutine.ID,
			State:       goroutine.State,
			Frames:      make([]FrameSummary, 0, len(goroutine.Frames)),
			FrameCounts: FrameCounts{},
		}
		for _, frame := range goroutine.Frames {
			kind := ClassifyFrame(frame)
			frameSummary := FrameSummary{
				Function: frame.Function,
				File:     frame.File,
				Line:     frame.Line,
				Kind:     kind,
			}
			summary.Frames = append(summary.Frames, frameSummary)
			summary.FrameCounts.add(kind)
			analysis.FrameCounts.add(kind)
		}
		analysis.Goroutines = append(analysis.Goroutines, summary)
	}

	if candidate, ok := FindCandidateLocation(&log); ok {
		analysis.Candidate = &candidate
	}

	return analysis
}

func (counts *FrameCounts) add(kind FrameKind) {
	counts.Total++
	switch kind {
	case FrameKindApplication:
		counts.Application++
	case FrameKindRuntime:
		counts.Runtime++
	case FrameKindUnknown:
		counts.Unknown++
	}
}
