package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ooi23/cronnext-cli"
)

func main() {
	expr, count, asJSON, from, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	sched, err := cronnext.Parse(expr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cronnext: %v\n", err)
		os.Exit(1)
	}
	times := sched.Next(from, count)
	if asJSON {
		labels := make([]string, 0, len(times))
		for _, t := range times {
			labels = append(labels, t.Format(time.RFC3339))
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(labels); err != nil {
			fmt.Fprintf(os.Stderr, "cronnext: %v\n", err)
			os.Exit(1)
		}
		return
	}
	for _, t := range times {
		fmt.Println(t.Format("2006-01-02 15:04 MST"))
	}
}

func parseArgs(args []string) (string, int, bool, time.Time, error) {
	count := 5
	asJSON := false
	from := time.Now()
	expr := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--count":
			i++
			if i >= len(args) {
				return "", 0, false, from, fmt.Errorf("--count needs a value")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n <= 0 {
				return "", 0, false, from, fmt.Errorf("--count must be positive")
			}
			count = n
		case "--json":
			asJSON = true
		case "--from":
			i++
			if i >= len(args) {
				return "", 0, false, from, fmt.Errorf("--from needs an RFC3339 timestamp")
			}
			t, err := time.Parse(time.RFC3339, args[i])
			if err != nil {
				return "", 0, false, from, fmt.Errorf("--from: %v", err)
			}
			from = t
		default:
			if strings.HasPrefix(args[i], "-") {
				return "", 0, false, from, fmt.Errorf("unknown flag %q", args[i])
			}
			if expr != "" {
				return "", 0, false, from, fmt.Errorf("unexpected argument %q", args[i])
			}
			expr = args[i]
		}
	}
	if expr == "" {
		return "", 0, false, from, fmt.Errorf("usage: cronnext <expression> [--count N] [--json] [--from RFC3339]")
	}
	return expr, count, asJSON, from, nil
}
