package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/zakiraghakishiyev/implex/internal/interpreter"
	"github.com/zakiraghakishiyev/implex/internal/lexer"
	"github.com/zakiraghakishiyev/implex/internal/parser"
	"github.com/zakiraghakishiyev/implex/internal/runtime"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("implex", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: implex -file <path> [-input n,n,...]")
		flags.PrintDefaults()
	}

	filePath := flags.String("file", "", "IMPlex source file (required)")
	inputText := flags.String("input", "", "comma-separated non-negative Int64 input values")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "implex: unexpected positional arguments: %s\n", strings.Join(flags.Args(), " "))
		flags.Usage()
		return 2
	}
	if *filePath == "" {
		fmt.Fprintln(stderr, "implex: missing required -file flag")
		flags.Usage()
		return 2
	}

	input, err := parseInputValues(*inputText)
	if err != nil {
		fmt.Fprintf(stderr, "implex: %v\n", err)
		return 2
	}

	source, err := os.ReadFile(*filePath)
	if err != nil {
		fmt.Fprintf(stderr, "implex: read source file %q: %v\n", *filePath, err)
		return 1
	}
	tokens, err := lexer.New(string(source)).Tokenize()
	if err != nil {
		fmt.Fprintf(stderr, "implex: %v\n", err)
		return 1
	}
	program, err := parser.New(tokens).ParseProgram()
	if err != nil {
		fmt.Fprintf(stderr, "implex: %v\n", err)
		return 1
	}

	state := runtime.NewRuntime(input)
	if err := interpreter.NewEvaluator(state).EvalProgram(program); err != nil {
		fmt.Fprintf(stderr, "implex: %v\n", err)
		return 1
	}
	for _, value := range state.OutputValues() {
		if _, err := fmt.Fprintln(stdout, value); err != nil {
			fmt.Fprintf(stderr, "implex: write output: %v\n", err)
			return 1
		}
	}
	return 0
}

func parseInputValues(input string) ([]runtime.Value, error) {
	if strings.TrimSpace(input) == "" {
		return []runtime.Value{}, nil
	}

	parts := strings.Split(input, ",")
	values := make([]runtime.Value, len(parts))
	for index, part := range parts {
		text := strings.TrimSpace(part)
		if text == "" {
			return nil, fmt.Errorf("input value %d is empty", index+1)
		}
		if strings.HasPrefix(text, "-") {
			return nil, fmt.Errorf("input value %d %q must be non-negative", index+1, text)
		}
		for i := 0; i < len(text); i++ {
			if text[i] < '0' || text[i] > '9' {
				return nil, fmt.Errorf("invalid input value %d %q: expected decimal digits", index+1, text)
			}
		}
		value, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("input value %d %q is outside the non-negative Int64 range", index+1, text)
		}
		values[index] = runtime.Value(value)
	}
	return values, nil
}
