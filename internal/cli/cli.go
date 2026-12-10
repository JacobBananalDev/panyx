package cli

import (
	"fmt"
	"io"
	"os"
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

// Run handles CLI arguments and returns a process exit code. stdin is reserved
// for analysis, which is not yet implemented. A nonempty NO_COLOR disables ANSI styling.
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
			style("Analysis is not implemented yet.", noticeColor),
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
	// Check file access now; input is not read until analysis is implemented.
	if args[1] != "-" {
		file, err := os.Open(args[1])
		if err != nil {
			fmt.Fprintf(stderr, "%s opening %q: %v\n", errorPrefix, args[1], err)
			return 1
		}
		if err := file.Close(); err != nil {
			fmt.Fprintf(stderr, "%s closing %q: %v\n", errorPrefix, args[1], err)
			return 1
		}
	}
	fmt.Fprintf(stderr, "%s analysis is not implemented yet\n", errorPrefix)
	return 1
}
