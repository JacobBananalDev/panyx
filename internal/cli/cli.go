package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/JacobBananalDev/panyx/internal/analyzer"
	"github.com/JacobBananalDev/panyx/internal/parser"
	"github.com/JacobBananalDev/panyx/internal/report"
)

const (
	headerColor  = "1;36"
	taglineColor = "35"
	usageColor   = "1;34"
	commandColor = "32"
	noticeColor  = "33"
	errorColor   = "1;31"
)

const helpTemplate = `%s
%s

%s
  %s  Analyze a panic log file
  %s       Read a panic log from stdin

%s
`

// Run handles CLI arguments and returns a process exit code. A nonempty
// NO_COLOR disables ANSI styling in the help and error messages.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	colorEnabled := os.Getenv("NO_COLOR") == ""
	style := func(text, color string) string {
		if !colorEnabled {
			return text
		}
		return "\x1b[" + color + "m" + text + "\x1b[0m"
	}
	usage := style("Usage:", usageColor)
	errorPrefix := style("error:", errorColor)

	if len(args) == 0 || (len(args) == 1 && (args[0] == "-h" || args[0] == "--help")) {
		if _, err := fmt.Fprintf(stdout, helpTemplate,
			style("PANYX", headerColor),
			style("Find the fault. Cut through the noise.", taglineColor),
			usage,
			style("panyx analyze <file>", commandColor),
			style("panyx analyze -", commandColor),
			style("Analysis is heuristic; it does not prove root cause.", noticeColor),
		); err != nil {
			fmt.Fprintf(stderr, "%s writing help: %v\n", errorPrefix, err)
			return 1
		}
		return 0
	}
	if args[0] != "analyze" {
		fmt.Fprintf(stderr, "%s Unknown Command\n", errorPrefix)
		return 2
	}
	if len(args) != 2 || args[1] == "" {
		fmt.Fprintf(stderr, "%s panyx analyze <file> (or - for stdin)\n", usage)
		return 2
	}
	log, err := parseInput(args[1], stdin)
	if err != nil {
		fmt.Fprintf(stderr, "%s %v\n", errorPrefix, err)
		return 1
	}

	analysis := analyzer.Analyze(*log)
	if err := report.Write(stdout, analysis); err != nil {
		fmt.Fprintf(stderr, "%s writing report: %v\n", errorPrefix, err)
		return 1
	}
	return 0
}

func parseInput(path string, stdin io.Reader) (*parser.Log, error) {
	if path == "-" {
		if stdin == nil {
			return nil, fmt.Errorf("reading stdin: no input reader")
		}
		log, err := parser.Parse(stdin)
		if err != nil {
			return nil, fmt.Errorf("reading stdin: %w", err)
		}
		return log, nil
	}

	file, err := os.Open(path) // #nosec G304 -- The CLI intentionally opens the path selected by its local user.
	if err != nil {
		return nil, fmt.Errorf("opening %q: %w", path, err)
	}

	log, parseErr := parser.Parse(file)
	closeErr := file.Close()
	if parseErr != nil {
		return nil, fmt.Errorf("reading %q: %w", path, parseErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("closing %q: %w", path, closeErr)
	}
	return log, nil
}
