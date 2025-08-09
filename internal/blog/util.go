package blog

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

func readFile(root *os.Root, name string) ([]byte, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	return io.ReadAll(file)
}

func multiGroupBy[T any](s []T, keyMap func(*T) []string) map[string][]*T {
	res := make(map[string][]*T)

	for i := range s {
		keys := keyMap(&s[i])
		for _, k := range keys {
			if _, ok := res[k]; !ok {
				res[k] = make([]*T, 0, 1)
			}

			res[k] = append(res[k], &s[i])
		}
	}

	return res
}

func removeExt(s string) string {
	ext := filepath.Ext(s)
	return strings.TrimSuffix(s, ext)
}
