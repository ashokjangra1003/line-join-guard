package main

import (
	"fmt"
	"strings"
)

type Input struct {
	Existing string `json:"existing"`
	Record   string `json:"record"`
}

// AppendLine appends one text record without accidentally merging it with an unterminated previous line.
func AppendLine(in Input) (string, error) {
	var zero string
	if in.Record == "" || strings.ContainsAny(in.Record, "\r\n") {
		return zero, fmt.Errorf("provide one nonempty record")
	}
	clean := strings.ReplaceAll(in.Existing, "\r\n", "")
	if strings.Contains(clean, "\r") {
		return zero, fmt.Errorf("bare carriage return")
	}
	sep := "\n"
	if strings.Contains(in.Existing, "\r\n") {
		if strings.Contains(clean, "\n") {
			return zero, fmt.Errorf("mixed line endings")
		}
		sep = "\r\n"
	}
	out := in.Existing
	if out != "" && !strings.HasSuffix(out, sep) {
		out += sep
	}
	return out + in.Record + sep, nil
}
