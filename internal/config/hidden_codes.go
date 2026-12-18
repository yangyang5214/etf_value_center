package config

import (
	"bufio"
	"os"
	"strings"
)

// LoadHiddenIndexCodes reads one index code per line from path.
// Empty lines and lines starting with # are ignored.
func LoadHiddenIndexCodes(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var out []string
	seen := make(map[string]struct{})
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, ok := seen[line]; ok {
			continue
		}
		seen[line] = struct{}{}
		out = append(out, line)
	}
	if err := scan.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

