# jfmt

An opinionated JSON formatter that collapses or expands objects and arrays based on line width, and aligns sibling objects in arrays into columns.

## Install

```sh
go install github.com/Canadadry/jfmt@latest
```

Or build from source:

```sh
git clone https://github.com/Canadadry/jfmt
cd jfmt
go build -o jfmt .
```

## Usage

```sh
jfmt file.json              # format a file
jfmt -w 120 file.json       # custom max line width (default: 80)
cat file.json | jfmt        # read from stdin
cat file.json | jfmt -w 120 # stdin with custom width
```

## Formatting rules

**Collapse to one line** when the result fits within the line width:

```json
{"kind": "fixed", "size": 100}
```

**Expand to multiple lines** when it doesn't fit:

```json
{
  "name": "test_no_children_fixed_position",
  "nodes": [...]
}
```

**Align sibling objects** in arrays into columns for readability:

```json
[
  {"kind": "fixed",    "size":  100},
  {"kind": "fixed",    "size": 2000},
  {"kind": "relative", "size":   50}
]
```

String values are left-aligned (padded after the comma), numbers are right-aligned.

## Development

```sh
go test ./...          # run tests
go build -o jfmt .     # build
```
