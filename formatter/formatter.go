package formatter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// node is an ordered JSON value tree parsed via json.Decoder tokens.
type node struct {
	kind string // "null" | "bool" | "number" | "string" | "array" | "object"
	raw  string // primitives only: their JSON representation
	keys []string
	obj  map[string]*node
	arr  []*node
}

func Format(reader io.Reader, writer io.Writer, lineWidth int) error {
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	root, err := parseNode(dec)
	if err != nil {
		return err
	}
	e := &emitter{lineWidth: lineWidth}
	e.emit(writer, root, 0, nil)
	return nil
}

func parseNode(dec *json.Decoder) (*node, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch v := tok.(type) {
	case json.Delim:
		if v == '{' {
			n := &node{kind: "object", obj: map[string]*node{}}
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key := keyTok.(string)
				val, err := parseNode(dec)
				if err != nil {
					return nil, err
				}
				n.keys = append(n.keys, key)
				n.obj[key] = val
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return n, nil
		}
		// '['
		n := &node{kind: "array"}
		for dec.More() {
			elem, err := parseNode(dec)
			if err != nil {
				return nil, err
			}
			n.arr = append(n.arr, elem)
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return n, nil
	case nil:
		return &node{kind: "null", raw: "null"}, nil
	case bool:
		if v {
			return &node{kind: "bool", raw: "true"}, nil
		}
		return &node{kind: "bool", raw: "false"}, nil
	case json.Number:
		return &node{kind: "number", raw: string(v)}, nil
	case string:
		b, _ := json.Marshal(v)
		return &node{kind: "string", raw: string(b)}, nil
	}
	return nil, fmt.Errorf("unexpected token %T", tok)
}

type emitter struct {
	lineWidth int
}

// emit writes n to w. colWidths is non-nil when n is an object inside an aligned array.
func (e *emitter) emit(w io.Writer, n *node, depth int, colWidths map[string]int) {
	indent := strings.Repeat("  ", depth)

	switch n.kind {
	case "array":
		widths := e.siblingsColWidths(n.arr)
		if e.needsAlignment(n.arr, widths) || e.measureInline(n)+depth*2 > e.lineWidth {
			fmt.Fprint(w, "[\n")
			for i, elem := range n.arr {
				fmt.Fprintf(w, "%s  ", indent)
				e.emit(w, elem, depth+1, widths)
				if i < len(n.arr)-1 {
					fmt.Fprint(w, ",")
				}
				fmt.Fprint(w, "\n")
			}
			fmt.Fprintf(w, "%s]", indent)
		} else {
			fmt.Fprint(w, e.renderInline(n, nil))
		}

	case "object":
		inlineLen := len(e.renderInline(n, colWidths))
		if inlineLen+depth*2 <= e.lineWidth {
			fmt.Fprint(w, e.renderInline(n, colWidths))
		} else {
			fmt.Fprint(w, "{\n")
			for i, k := range n.keys {
				fmt.Fprintf(w, "%s  %s: ", indent, jsonQuote(k))
				e.emit(w, n.obj[k], depth+1, nil)
				if i < len(n.keys)-1 {
					fmt.Fprint(w, ",")
				}
				fmt.Fprint(w, "\n")
			}
			fmt.Fprintf(w, "%s}", indent)
		}

	default:
		fmt.Fprint(w, n.raw)
	}
}

func (e *emitter) renderInline(n *node, colWidths map[string]int) string {
	switch n.kind {
	case "object":
		var sb strings.Builder
		sb.WriteString("{")
		for i, k := range n.keys {
			if i > 0 {
				// Separator: comma, then spaces.
				// String padding goes here (after comma) so the value itself stays clean.
				sb.WriteString(",")
				spaces := 1
				if colWidths != nil {
					prevK := n.keys[i-1]
					prevRaw := e.renderInline(n.obj[prevK], nil)
					if n.obj[prevK].kind != "number" {
						if extra := colWidths[prevK] - len(prevRaw); extra > 0 {
							spaces += extra
						}
					}
				}
				sb.WriteString(strings.Repeat(" ", spaces))
			}
			sb.WriteString(jsonQuote(k))
			sb.WriteString(": ")
			raw := e.renderInline(n.obj[k], nil)
			// Numbers are left-padded (right-aligned) inside the value.
			if colWidths != nil && n.obj[k].kind == "number" {
				for len(raw) < colWidths[k] {
					raw = " " + raw
				}
			}
			sb.WriteString(raw)
		}
		sb.WriteString("}")
		return sb.String()

	case "array":
		var sb strings.Builder
		sb.WriteString("[")
		for i, elem := range n.arr {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(e.renderInline(elem, nil))
		}
		sb.WriteString("]")
		return sb.String()

	default:
		return n.raw
	}
}

func (e *emitter) measureInline(n *node) int {
	return len(e.renderInline(n, nil))
}

// siblingsColWidths returns key→maxValueWidth when arr contains ≥2 object elements.
func (e *emitter) siblingsColWidths(arr []*node) map[string]int {
	if len(arr) < 2 {
		return nil
	}
	widths := map[string]int{}
	for _, elem := range arr {
		if elem.kind != "object" {
			return nil
		}
		for k, v := range elem.obj {
			w := len(e.renderInline(v, nil))
			if w > widths[k] {
				widths[k] = w
			}
		}
	}
	return widths
}

// needsAlignment returns true when at least one value is shorter than its column max,
// meaning padding would actually be applied. Identical siblings → false (no expansion needed).
func (e *emitter) needsAlignment(arr []*node, widths map[string]int) bool {
	if widths == nil {
		return false
	}
	for _, elem := range arr {
		if elem.kind != "object" {
			return false
		}
		for k, v := range elem.obj {
			if len(e.renderInline(v, nil)) < widths[k] {
				return true
			}
		}
	}
	return false
}

func jsonQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
