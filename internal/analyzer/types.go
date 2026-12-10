package analyzer

// PanicKind describes a recognized panic-message pattern.
type PanicKind string

const (
	PanicKindUnknown               PanicKind = "unknown"
	PanicKindNilPointer            PanicKind = "nil_pointer_dereference"
	PanicKindIndexOutOfRange       PanicKind = "index_out_of_range"
	PanicKindSliceBoundsOutOfRange PanicKind = "slice_bounds_out_of_range"
)

// FrameKind describes a heuristic classification of a parsed stack frame.
type FrameKind string

const (
	FrameKindUnknown     FrameKind = "unknown"
	FrameKindApplication FrameKind = "application"
	FrameKindRuntime     FrameKind = "runtime"
)

// CandidateLocation is a likely application location, not a confirmed cause.
type CandidateLocation struct {
	GoroutineID int
	Function    string
	File        string
	Line        int
}

// FrameCounts summarizes frame classifications in a log or goroutine.
type FrameCounts struct {
	Total       int
	Application int
	Runtime     int
	Unknown     int
}

// FrameSummary contains the parsed details and heuristic classification of a frame.
type FrameSummary struct {
	Function string
	File     string
	Line     int
	Kind     FrameKind
}

// GoroutineSummary contains frame details and counts for one goroutine.
type GoroutineSummary struct {
	ID          int
	State       string
	Frames      []FrameSummary
	FrameCounts FrameCounts
}

// Analysis combines panic classification, a candidate location, and stack summaries.
type Analysis struct {
	PanicMessage string
	PanicKind    PanicKind
	Candidate    *CandidateLocation
	Goroutines   []GoroutineSummary
	FrameCounts  FrameCounts
}
