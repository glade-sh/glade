# apex-parser

Tree-sitter based Salesforce Apex declaration parser for `glade`.

This module provides declaration extraction for `glade`. It vendors the generated Apex parser from `aheber/tree-sitter-sfapex` and uses the official `github.com/tree-sitter/go-tree-sitter` Go binding.

## Scope

The parser extracts structural declarations:

- classes, interfaces, enums, and triggers
- methods, constructors, fields, properties, initializers, and nested types
- modifiers, parameters, accessors, ranges, trigger object names, and trigger events

It does not execute Apex and does not replace `glade`'s VM parser.

The parser preserves one current `glade` edge case: Apex methods named `void`.
Bare calls such as `return void(requests);` are normalized before parsing with
a same-length sentinel so source offsets remain stable.

## Package

The public Go package name is `apexast` to match `glade`'s current internal package vocabulary.

```go
import apexast "github.com/glade-sh/apex-parser"

parser := apexast.NewParser()
file := parser.ParseSource("Hello.cls", "public class Hello {}")
```

## Upstream grammar

Vendored from:

`aheber/tree-sitter-sfapex` commit `94f1e55064e1136738c30ea9a326e63406107a35`

## Benchmark

On an Apple M2 Pro, the synthetic 40-method class benchmark measured about 1.5 ms/op with roughly 136 KB/op and 2,127 allocs/op.

Against a local corpus checked out at `acme/` (ignored by git), the parser handled 3,099 Apex files with zero failures in about 3.5 seconds, or about 1.13 ms/file.

## Build requirements

Real parsing requires CGO because this module uses the generated tree-sitter Apex parser written in C. With `CGO_ENABLED=0`, the module still builds, but parsing returns a diagnostic with code `APEXPARSECGO`.

## Release checks

```sh
scripts/check.sh
```

The CI workflow runs CGO tests on Linux and macOS and verifies the no-CGO fallback on Linux.

## Fuzzing

`FuzzParseSource` (`fuzz_parse_test.go`) feeds arbitrary bytes through the cgo parse path, the incremental re-parse path, the AST path and the declaration walk. Malformed input must produce diagnostics, never a panic or native memory fault.

Run it locally on Linux with AddressSanitizer so the C parser's memory errors are detected:

```sh
cd third_party/glade-apex-parser
CGO_ENABLED=1 CC=clang go test -asan -run '^$' -fuzz '^FuzzParseSource$' -fuzztime 5m .
```

Go does not support `-asan` on macOS; there, drop `-asan` for a plain fuzz run (no memory-safety detection).

The `Parser Fuzz` workflow runs the same command weekly (Sunday 06:17 UTC) and on manual dispatch with a configurable duration (default 20 minutes). On failure it uploads `testdata/fuzz` as an artifact.

To reproduce a crasher, place the downloaded file under `testdata/fuzz/FuzzParseSource/` and run `go test -run FuzzParseSource/<file-name> .` (add `-asan` on Linux). Fix the bug and commit the file as a regression seed.
