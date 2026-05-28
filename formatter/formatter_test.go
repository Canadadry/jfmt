package formatter_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Canadadry/jfmt/formatter"
)

func TestFormat(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		input    string
		expected string
	}{
		"pretty-printed flat object collapses to one line": {
			input: `{
  "kind": "fixed",
  "size": 100
}`,
			expected: `{"kind": "fixed", "size": 100}`,
		},
		"nested object with scalar-only children all inline": {
			input: `{
  "painter": { "kind": "none" },
  "pos": { "x": 10, "y": 10 }
}`,
			expected: `{"painter": {"kind": "none"}, "pos": {"x": 10, "y": 10}}`,
		},
		"complex nested document inner nodes collapse outer expands": {
			input: `{
  "name": "test_no_children_fixed_position",
  "nodes": [
    {
      "painter": { "kind": "none" },
      "pos": { "x": 10, "y": 10 },
      "size": [{"kind": "fixed", "size": 100}, {"kind": "fixed", "size": 100}],
      "first_children": -1,
      "last_children": -1,
      "next": -1
    }
  ]
}`,
			expected: `{
  "name": "test_no_children_fixed_position",
  "nodes": [
    {
      "painter": {"kind": "none"},
      "pos": {"x": 10, "y": 10},
      "size": [{"kind": "fixed", "size": 100}, {"kind": "fixed", "size": 100}],
      "first_children": -1,
      "last_children": -1,
      "next": -1
    }
  ]
}`,
		},
		"array of 2 sibling objects values aligned": {
			input: `[{"size": 100, "kind": "fixed"}, {"size": 2000, "kind": "fixed"}]`,
			expected: `[
  {"size":  100, "kind": "fixed"},
  {"size": 2000, "kind": "fixed"}
]`,
		},
		"minified array of 5 sibling objects each fits inline aligned": {
			input: `[{"kind":"fixed","size":100},{"kind":"fixed","size":2000},{"kind":"relative","size":50},{"kind":"fixed","size":7},{"kind":"relative","size":333}]`,
			expected: `[
  {"kind": "fixed",    "size":  100},
  {"kind": "fixed",    "size": 2000},
  {"kind": "relative", "size":   50},
  {"kind": "fixed",    "size":    7},
  {"kind": "relative", "size":  333}
]`,
		},
		"fully pretty-printed array of 5 objects same output as minified": {
			input: `[
  {
    "kind": "fixed",
    "size": 100
  },
  {
    "kind": "fixed",
    "size": 2000
  },
  {
    "kind": "relative",
    "size": 50
  },
  {
    "kind": "fixed",
    "size": 7
  },
  {
    "kind": "relative",
    "size": 333
  }
]`,
			expected: `[
  {"kind": "fixed",    "size":  100},
  {"kind": "fixed",    "size": 2000},
  {"kind": "relative", "size":   50},
  {"kind": "fixed",    "size":    7},
  {"kind": "relative", "size":  333}
]`,
		},
		"array of 5 siblings nested inside parent object": {
			input: `{
  "name": "my_widget",
  "size": [
    {"kind": "fixed", "size": 100},
    {"kind": "fixed", "size": 2000},
    {"kind": "relative", "size": 50},
    {"kind": "fixed", "size": 7},
    {"kind": "relative", "size": 333}
  ]
}`,
			expected: `{
  "name": "my_widget",
  "size": [
    {"kind": "fixed",    "size":  100},
    {"kind": "fixed",    "size": 2000},
    {"kind": "relative", "size":   50},
    {"kind": "fixed",    "size":    7},
    {"kind": "relative", "size":  333}
  ]
}`,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			err := formatter.Format(strings.NewReader(tt.input), &buf, 80)
			if err != nil {
				t.Fatalf("Format returned error: %v", err)
			}
			if got := buf.String(); got != tt.expected {
				t.Errorf("output mismatch\ngot:\n%s\n\nwant:\n%s", got, tt.expected)
			}
		})
	}
}
