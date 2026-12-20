# Line Join Guard

Append one text record without accidentally merging it with an unterminated previous line.

**Go 1.22+** · Standard library · Text boundaries

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a missing final newline. To try your own data, send one JSON object to standard input.

```json
{"existing":"first\nsecond","record":"third"}
```

The result is written to standard output.

```json
"first\nsecond\nthird\n"
```

## How it works

Preserve the original text and detect LF or CRLF from existing complete lines. Insert one missing separator when necessary. The new record must be one nonempty line. Reject mixed or bare carriage returns to avoid guessing. This operates on strings in memory.

Read [the implementation](append_line.go) and [the test cases](append_line_test.go) together. The tests also cover Windows line endings, an empty file and a multiline record. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Test chunked reads where a CRLF pair crosses a buffer boundary.
