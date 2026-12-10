package parser

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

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

func Parse(r io.Reader) (*Log, error) {
	log := &Log{}
	scanner := bufio.NewScanner(r)
	var current *Goroutine
	var pending *Frame
	panicMessageFound := false

	flushPending := func() {
		if pending == nil {
			return
		}
		current.Frames = append(current.Frames, *pending)
		pending = nil
	}

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		if strings.HasPrefix(line, "panic:") {
			flushPending()
			if !panicMessageFound {
				log.PanicMessage = strings.TrimSpace(strings.TrimPrefix(line, "panic:"))
				panicMessageFound = true
			} else if current == nil {
				log.UnknownLines = append(log.UnknownLines, line)
			} else {
				current.UnknownLines = append(current.UnknownLines, line)
			}
			continue
		}

		if id, state, ok := parseGoroutineHeader(line); ok {
			flushPending()
			log.Goroutines = append(log.Goroutines, Goroutine{ID: id, State: state})
			current = &log.Goroutines[len(log.Goroutines)-1]
			continue
		}

		if current == nil {
			log.UnknownLines = append(log.UnknownLines, line)
			continue
		}

		if isLocationLine(line) {
			if pending == nil {
				current.UnknownLines = append(current.UnknownLines, line)
				continue
			}

			pending.RawLines = append(pending.RawLines, line)
			if file, lineNumber, ok := parseLocation(line); ok {
				pending.File = file
				pending.Line = lineNumber
			}
			current.Frames = append(current.Frames, *pending)
			pending = nil
			continue
		}

		if isFunctionLine(line) {
			flushPending()
			pending = &Frame{
				Function: strings.TrimSpace(line),
				RawLines: []string{line},
			}
			continue
		}

		flushPending()
		current.UnknownLines = append(current.UnknownLines, line)
	}

	flushPending()
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan panic log: %w", err)
	}

	return log, nil
}

func parseGoroutineHeader(line string) (int, string, bool) {
	if !strings.HasPrefix(line, "goroutine ") || !strings.HasSuffix(line, ":") {
		return 0, "", false
	}

	header := strings.TrimSuffix(strings.TrimPrefix(line, "goroutine "), ":")
	stateStart := strings.Index(header, " [")
	if stateStart < 1 || !strings.HasSuffix(header, "]") {
		return 0, "", false
	}

	id, err := strconv.Atoi(header[:stateStart])
	state := header[stateStart+2 : len(header)-1]
	if err != nil || state == "" {
		return 0, "", false
	}
	return id, state, true
}

func isLocationLine(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
}

func isFunctionLine(line string) bool {
	return strings.HasPrefix(line, "created by ") ||
		(strings.Contains(line, "(") && strings.HasSuffix(strings.TrimSpace(line), ")"))
}

func parseLocation(line string) (string, int, bool) {
	line = strings.TrimSpace(line)
	separator := strings.LastIndex(line, ":")
	if separator <= 0 || separator == len(line)-1 {
		return "", 0, false
	}

	numberEnd := separator + 1
	for numberEnd < len(line) && line[numberEnd] >= '0' && line[numberEnd] <= '9' {
		numberEnd++
	}
	if numberEnd == separator+1 {
		return "", 0, false
	}

	lineNumber, err := strconv.Atoi(line[separator+1 : numberEnd])
	if err != nil || lineNumber < 1 {
		return "", 0, false
	}
	return line[:separator], lineNumber, true
}
