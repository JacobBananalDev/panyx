package parser

type Log struct {
	PanicMessage string
	Goroutines   []Goroutine
	UnknownLines []string
}

type Goroutine struct {
	ID           int
	State        string
	Frames       []Frame
	UnknownLines []string
}

type Frame struct {
	Function string
	File     string
	Line     int
	RawLines []string
}
