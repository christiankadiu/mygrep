# mygrep

Small command-line tool for searching text in files.

## Build

```sh
go build -o bin/mygrep ./cmd/mygrep
```

## Usage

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

Generate a larger input file:

```sh
go run ./benchmarks/generate -out benchmarks/generated/large.txt -lines 1000000 -pattern hello -match-every 10
```

Build and compare output with `grep`:

```sh
go build -o bin/mygrep ./cmd/mygrep
bin/mygrep hello benchmarks/generated/large.txt > /tmp/mygrep.out
grep hello benchmarks/generated/large.txt > /tmp/grep.out
diff /tmp/mygrep.out /tmp/grep.out
```

Measure runtime:

```sh
time bin/mygrep hello benchmarks/generated/large.txt > /tmp/mygrep.out
time grep hello benchmarks/generated/large.txt > /tmp/grep.out
```
