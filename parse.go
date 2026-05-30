package cronnext

import (
	"fmt"
	"strconv"
	"strings"
)

type spec struct {
	name     string
	min, max int
	names    map[string]int
}

type field struct {
	values map[int]bool
	star   bool
}

// Schedule is a parsed five-field cron expression.
type Schedule struct {
	minute, hour, dom, month, dow field
}

var monthNames = map[string]int{
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
	"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
}

var dayNames = map[string]int{
	"sun": 0, "mon": 1, "tue": 2, "wed": 3, "thu": 4, "fri": 5, "sat": 6,
}

// Parse parses a five-field cron expression.
func Parse(expr string) (*Schedule, error) {
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return nil, fmt.Errorf("want 5 fields, got %d", len(parts))
	}
	specs := []spec{
		{"minute", 0, 59, nil},
		{"hour", 0, 23, nil},
		{"day of month", 1, 31, nil},
		{"month", 1, 12, monthNames},
		{"day of week", 0, 6, dayNames},
	}
	var out [5]field
	for i, part := range parts {
		f, err := parseField(part, specs[i])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", specs[i].name, err)
		}
		out[i] = f
	}
	return &Schedule{minute: out[0], hour: out[1], dom: out[2], month: out[3], dow: out[4]}, nil
}

func parseField(part string, s spec) (field, error) {
	if part == "" {
		return field{}, fmt.Errorf("empty field")
	}
	f := field{values: map[int]bool{}, star: part == "*"}
	for _, item := range strings.Split(part, ",") {
		if item == "" {
			return field{}, fmt.Errorf("empty list item")
		}
		if err := parseItem(item, s, &f); err != nil {
			return field{}, err
		}
	}
	if len(f.values) == 0 {
		return field{}, fmt.Errorf("no values")
	}
	return f, nil
}

func parseItem(item string, s spec, f *field) error {
	step, base := 1, item
	if i := strings.IndexByte(item, '/'); i >= 0 {
		if i == 0 || i == len(item)-1 {
			return fmt.Errorf("bad step %q", item)
		}
		n, err := strconv.Atoi(item[i+1:])
		if err != nil || n <= 0 {
			return fmt.Errorf("bad step %q", item)
		}
		step, base = n, item[:i]
	}
	start, end := s.min, s.max
	if base != "*" {
		if strings.Contains(base, "-") {
			b := strings.SplitN(base, "-", 2)
			var err error
			start, err = parseValue(b[0], s)
			if err != nil {
				return err
			}
			end, err = parseValue(b[1], s)
			if err != nil {
				return err
			}
			if start > end {
				return fmt.Errorf("range start after end %q", base)
			}
		} else {
			v, err := parseValue(base, s)
			if err != nil {
				return err
			}
			start, end = v, v
			if step > 1 {
				end = s.max
			}
		}
	}
	for v := start; v <= end; v += step {
		f.values[v] = true
	}
	return nil
}

func parseValue(raw string, s spec) (int, error) {
	if s.names != nil {
		if v, ok := s.names[strings.ToLower(raw)]; ok {
			return v, nil
		}
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("bad value %q", raw)
	}
	if v < s.min || v > s.max {
		return 0, fmt.Errorf("value %d out of range %d-%d", v, s.min, s.max)
	}
	return v, nil
}
