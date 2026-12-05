# mygrep

Small command-line tool for searching text in files.

## Build

Requires Go (the module declares Go 1.19). The CLI uses only the Go standard library.

```sh
go build -o bin/mygrep ./cmd/mygrep
```

## Usage

The pattern is a literal substring. A completed search exits with status 0,
including when no lines match. I/O errors return 1 and invalid arguments return 2.
The CLI reads the entire input file into memory.

```sh
mygrep [flags] PATTERN FILE
```

Examples:

```sh
bin/mygrep hello file.txt
bin/mygrep -n hello file.txt
bin/mygrep -i hello file.txt
bin/mygrep -v hello file.txt
bin/mygrep -c hello file.txt
bin/mygrep -l hello file.txt
```

Flags:

```text
-n  show line numbers
-i  ignore case
-v  invert match
-c  print only the match count
-l  print only the file name when there is at least one match
```

Flags can be combined:

```sh
bin/mygrep -n -i hello file.txt
bin/mygrep -c -v hello file.txt
```

## Test

```sh
go test ./...
```

## Benchmark data

Generate a larger input file (the generator overwrites the output path):

```sh
go run ./benchmarks/generate -out benchmarks/generated/large.txt -lines 1000000 -pattern hello -match-every 10
```

Build and compare output with `grep`:

```sh
go build -o bin/mygrep ./cmd/mygrep
(
  set -e
  results=$(mktemp -d)
  trap 'rm -rf "$results"' EXIT
  bin/mygrep hello benchmarks/generated/large.txt > "$results/mygrep.out"
  grep hello benchmarks/generated/large.txt > "$results/grep.out"
  diff "$results/mygrep.out" "$results/grep.out"
)
```

Measure runtime:

```sh
time bin/mygrep hello benchmarks/generated/large.txt > /dev/null
time grep hello benchmarks/generated/large.txt > /dev/null
```
