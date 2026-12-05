<!-- markdownlint-disable MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-textemplate?sort=semver)](https://github.com/aileron-projects/go-textemplate/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-textemplate.svg)](https://pkg.go.dev/github.com/aileron-projects/go-textemplate)
[![Test](https://github.com/aileron-projects/go-textemplate/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-textemplate/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-textemplate)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-textemplate)

</div>

# go-textemplate

**Simple and fast text template engine for Go.**

`go-textemplate` only replaces tags such as `{{ name }}` with values.
No loops, no conditions, no functions in templates.
If you need those, use [text/template](https://pkg.go.dev/text/template).

## Features

- Customizable brackets (`{{ }}`, `% %`, `${ }`, ...)
- Nested map access with dots (`{{ foo.bar.baz }}`)
- Many value types (strings, numbers, Stringer, functions, ...)
- Default values and custom not-found handler
- Fast and few allocations (see [Benchmarks](#benchmarks))
- Standard library only

## Installation

```sh
go get github.com/aileron-projects/go-textemplate
```

## Quick Start

```go
tpl := textemplate.New(`Hello {{ value }}!!`, "{{", "}}")
fmt.Println(tpl.MustExecuteString(map[string]any{"value": "world"}))
// Output: Hello world!!
```

Parse a template once with `New` and execute it many times.

## Template Syntax

| Item     | Rule                                                                                 |
| -------- | ------------------------------------------------------------------------------------ |
| Tag name | `[0-9a-zA-Z_\-]+(?:\.[0-9a-zA-Z_\-]+)*` (e.g. `foo`, `foo-bar`, `foo.bar.baz`)        |
| Dots     | Used only for nested map access. Must not be leading, trailing or consecutive.       |
| Spaces   | Spaces around the tag name are ignored. `{{foo}}` equals `{{ foo }}`.                |
| Brackets | Any string pair given to `New(tpl, start, end)`.                                     |
| Escape   | Escape brackets in the form of [regexp.QuoteMeta](https://pkg.go.dev/regexp#QuoteMeta) (e.g. `\{\{` for `{{`). |

### Value Lookup Order

Each tag is resolved in the following order. The first match wins.

1. Values passed to `Execute*` (map or `TagFunc`)
2. Default values registered by `WithDefaults`
3. Not-found handler registered by `WithNotFound`
4. Otherwise, the tag is output as it is (e.g. `{{foo}}`)

### Supported Types

| Kind      | Types                                                                                         |
| --------- | --------------------------------------------------------------------------------------------- |
| Basic     | `string`, `[]byte`, `bool`                                                                    |
| Numbers   | `int*`, `uint*`, `float32`, `float64`, `complex64`, `complex128`                              |
| Interface | `interface{ String() string }`, `interface{ Bytes() []byte }`, `interface{ Append([]byte) []byte }` |
| Function  | `func() string`, `func() []byte`                                                              |
| Others    | Formatted with `fmt.Append`                                                                   |

## API Overview

| Method                                                   | Input            | Output              |
| -------------------------------------------------------- | ---------------- | ------------------- |
| `Execute` / `ExecuteString` / `ExecuteWriter`             | `map[string]any` | `[]byte` / `string` / `io.Writer` |
| `ExecuteFunc` / `ExecuteFuncString` / `ExecuteWriterFunc` | `TagFunc`        | `[]byte` / `string` / `io.Writer` |

`Must*` variants panic instead of returning an error.
See [GoDoc](https://pkg.go.dev/github.com/aileron-projects/go-textemplate) for details.

## Examples

More runnable examples are in [example_test.go](./example_test.go).

### Nested map

```go
tpl := textemplate.New(`{{ foo.bar }}`, "{{", "}}")
values := map[string]any{
    "foo": map[string]any{"bar": "FOO.BAR"},
}
fmt.Println(tpl.MustExecuteString(values)) // FOO.BAR
```

### Tag function

```go
tpl := textemplate.New(`Hello {{ name }}`, "{{", "}}")
out := tpl.MustExecuteFuncString(func(tag string) ([]byte, bool) {
    return []byte(strings.ToUpper(tag)), true
})
fmt.Println(out) // Hello NAME
```

### Defaults and not-found handler

```go
tpl := textemplate.New(`{{ a }} {{ b }}`, "{{", "}}")
tpl.WithDefaults(map[string]any{"a": "default-a"})
tpl.WithNotFound(func(w io.Writer, tag string) error {
    _, err := w.Write([]byte("#NotFound:" + tag))
    return err
})
fmt.Println(tpl.MustExecuteString(nil)) // default-a #NotFound:b
```

### Escape brackets

```go
tpl := textemplate.New(`\{\{ "Hello": "{{ value }}" \}\}`, "{{", "}}")
fmt.Println(tpl.MustExecuteString(map[string]any{"value": "world!!"}))
// {{ "Hello": "world!!" }}
```

## Benchmarks

Results depend on the environment. Run them yourself with:

```sh
go test -bench . -benchmem
```

Various types template ([benchmark_test.go](./benchmark_test.go)):

```txt
BenchmarkTextemplate-8    822277   1359 ns/op    496 B/op    3 allocs/op  ← this library
BenchmarkTextTemplate-8   301384   4457 ns/op   1136 B/op   38 allocs/op  ← text/template
```

URL-like string template ([_compare_benchmark_test.go](./_compare_benchmark_test.go)):

```txt
BenchmarkFmtFprintf-8                 5278726    357.0 ns/op   144 B/op    2 allocs/op
BenchmarkStringsReplaceAll-8          1416745    785.9 ns/op   528 B/op    6 allocs/op
BenchmarkStdTextTemplate-8             847612   2360.0 ns/op   560 B/op   17 allocs/op
BenchmarkFasttemplate-8               1400848    731.0 ns/op   344 B/op    9 allocs/op
BenchmarkTextemplateExecute-8         2457674    467.1 ns/op   256 B/op    4 allocs/op  ← this library
BenchmarkTextemplateExecuteString-8   1848076    580.1 ns/op   352 B/op    5 allocs/op  ← this library
BenchmarkTextemplateExecuteWriter-8   2002717    505.3 ns/op   336 B/op    5 allocs/op  ← this library
```

> [!NOTE]
> `_compare_benchmark_test.go` is ignored by `go test` to keep this module dependency free.
> To run it, rename the file without the leading `_` and run `go get github.com/valyala/fasttemplate`.

## References

- [text/template](https://pkg.go.dev/text/template)
- [valyala/fasttemplate](https://github.com/valyala/fasttemplate)
