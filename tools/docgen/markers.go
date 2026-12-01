package main

import (
	"fmt"
	"regexp"
	"strings"
)

var markerRe = regexp.MustCompile(`<!-- docgen:([a-z0-9-]+):(start|end) -->`)

// replaceSections replaces the content between each pair of markers with the generated text.
// It keeps the line ending style (LF or CRLF) of the original file.
func replaceSections(content string, sections map[string]string) (string, error) {
	newline := "\n"
	if strings.Contains(content, "\r\n") {
		newline = "\r\n"
	}
	matches := markerRe.FindAllStringSubmatchIndex(content, -1)
	var b strings.Builder
	last := 0
	for i := 0; i < len(matches); i++ {
		m := matches[i]
		name, kind := content[m[2]:m[3]], content[m[4]:m[5]]
		if kind != "start" {
			return "", fmt.Errorf("end marker without start: docgen:%s", name)
		}
		if i+1 >= len(matches) {
			return "", fmt.Errorf("marker without end: docgen:%s", name)
		}
		end := matches[i+1]
		endName, endKind := content[end[2]:end[3]], content[end[4]:end[5]]
		if endKind != "end" || endName != name {
			return "", fmt.Errorf("expected docgen:%s:end, found docgen:%s:%s", name, endName, endKind)
		}
		generated, ok := sections[name]
		if !ok {
			return "", fmt.Errorf("unknown section: docgen:%s", name)
		}
		body := strings.ReplaceAll(strings.TrimRight(generated, "\n"), "\n", newline)
		b.WriteString(content[last:m[1]])
		b.WriteString(newline + newline + body + newline + newline)
		last = end[0]
		i++
	}
	b.WriteString(content[last:])
	return b.String(), nil
}
