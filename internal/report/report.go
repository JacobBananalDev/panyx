package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/JacobBananalDev/panyx/internal/analyzer"
)

// Write renders an analysis as deterministic plain text.
func Write(w io.Writer, analysis analyzer.Analysis) error {
	if w == nil {
		return fmt.Errorf("write report: nil writer")
	}

	var output strings.Builder
	output.WriteString("PANYX panic analysis\n\n")
	if analysis.PanicMessage == "" {
		output.WriteString("Panic message: (not found)\n")
	} else {
		fmt.Fprintf(&output, "Panic message: %s\n", analysis.PanicMessage)
	}
	fmt.Fprintf(&output, "Panic classification: %s\n", panicKindLabel(analysis.PanicKind))

	if analysis.Candidate == nil {
		output.WriteString("Likely failure location: unavailable (no application candidate identified)\n")
	} else {
		candidate := analysis.Candidate
		fmt.Fprintf(&output, "Likely failure location (heuristic candidate): %s", candidate.Function)
		if location := formatLocation(candidate.File, candidate.Line); location != "" {
			fmt.Fprintf(&output, " at %s", location)
		} else {
			output.WriteString(" (source location unavailable)")
		}
		output.WriteByte('\n')
	}

	output.WriteByte('\n')
	fmt.Fprintf(&output, "Summary: %s; %s\n",
		countPhrase(len(analysis.Goroutines), "goroutine", "goroutines"),
		frameCountsLabel(analysis.FrameCounts))

	for _, goroutine := range analysis.Goroutines {
		output.WriteByte('\n')
		fmt.Fprintf(&output, "Goroutine %d [%s]: %s\n",
			goroutine.ID, goroutine.State, frameCountsLabel(goroutine.FrameCounts))
		for _, frame := range goroutine.Frames {
			function := frame.Function
			if function == "" {
				function = "<function unavailable>"
			}
			fmt.Fprintf(&output, "  [%s] %s\n", frameKindLabel(frame.Kind), function)
			if location := formatLocation(frame.File, frame.Line); location != "" {
				fmt.Fprintf(&output, "    %s\n", location)
			}
		}
	}

	if _, err := io.WriteString(w, output.String()); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

func panicKindLabel(kind analyzer.PanicKind) string {
	switch kind {
	case analyzer.PanicKindNilPointer:
		return "nil pointer dereference (message pattern)"
	case analyzer.PanicKindIndexOutOfRange:
		return "index out of range (message pattern)"
	case analyzer.PanicKindSliceBoundsOutOfRange:
		return "slice bounds out of range (message pattern)"
	default:
		return "unclassified"
	}
}

func frameKindLabel(kind analyzer.FrameKind) string {
	switch kind {
	case analyzer.FrameKindApplication:
		return "application candidate"
	case analyzer.FrameKindRuntime:
		return "runtime"
	default:
		return "unknown"
	}
}

func frameCountsLabel(counts analyzer.FrameCounts) string {
	return fmt.Sprintf("%s (%s, %s, %s)",
		countPhrase(counts.Total, "frame", "frames"),
		countPhrase(counts.Application, "application candidate", "application candidates"),
		countPhrase(counts.Runtime, "runtime frame", "runtime frames"),
		countPhrase(counts.Unknown, "unknown frame", "unknown frames"))
}

func countPhrase(count int, singular, plural string) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, singular)
	}
	return fmt.Sprintf("%d %s", count, plural)
}

func formatLocation(file string, line int) string {
	switch {
	case file != "" && line > 0:
		return fmt.Sprintf("%s:%d", file, line)
	case file != "":
		return file
	case line > 0:
		return fmt.Sprintf("line %d", line)
	default:
		return ""
	}
}
