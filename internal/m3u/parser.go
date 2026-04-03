// Package m3u provides a parser for M3U/M3U8 playlist files.
package m3u

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// Entry holds the parsed data for a single stream entry.
type Entry struct {
	Name    string
	URL     string
	Group   string
	Logo    string
	TvgID   string
	TvgName string
}

var attrRe = regexp.MustCompile(`([\w-]+)="([^"]*)"`)

// Parse reads an M3U playlist from r and returns a slice of entries.
func Parse(r io.Reader) ([]Entry, error) {
	const maxTokenSize = 2 * 1024 * 1024 // 2 MB per line
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, maxTokenSize), maxTokenSize)

	var entries []Entry
	var current *Entry

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.EqualFold(line, "#extm3u") {
			continue
		}

		if strings.HasPrefix(strings.ToUpper(line), "#EXTINF:") {
			current = &Entry{}
			for _, m := range attrRe.FindAllStringSubmatch(line, -1) {
				key := strings.ToLower(m[1])
				val := m[2]
				switch key {
				case "tvg-id":
					current.TvgID = val
				case "tvg-name":
					current.TvgName = val
				case "tvg-logo":
					current.Logo = val
				case "group-title":
					current.Group = val
				}
			}
			// Channel display name is the text after the last comma.
			if idx := strings.LastIndex(line, ","); idx != -1 {
				current.Name = strings.TrimSpace(line[idx+1:])
			}
			if current.Name == "" {
				current.Name = current.TvgName
			}
			continue
		}

		// Skip other directives; only consume non-directive lines as URLs.
		if !strings.HasPrefix(line, "#") && current != nil {
			current.URL = line
			if current.Name == "" {
				current.Name = line
			}
			entries = append(entries, *current)
			current = nil
		}
	}

	return entries, scanner.Err()
}
