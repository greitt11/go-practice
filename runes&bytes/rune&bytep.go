package main

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

func firstN(s string, n int) string {
	if utf8.RuneCountInString(s) < n {
		return s
	}
	r := []rune(s)
	return string(r[:n])
}

func joinWords(words []string, sep string) string {
	var res strings.Builder
	var sumlenwords int
	for i := 0; i < len(words); i++ {
		sumlenwords += len(words[i])
	}
	sumlenwords += len(sep) * (len(words) - 1)
	if sumlenwords > 0 {
		res.Grow(sumlenwords)
	}

	for i := 0; i < len(words); i++ {
		res.WriteString(words[i])
		if i != len(words)-1 {
			res.WriteString(sep)
		}
	}
	return res.String()
}

func lineID(line string) string {
	if len(line) < 8 {
		res := strings.Clone(line)
		return res
	}
	res := strings.Clone(line[:8])
	return res
}

func hasError(data []byte) bool {
	return bytes.Contains(data, []byte("error"))
}
func cleanLine(data []byte) []byte {
	return bytes.TrimSpace(data)
}

func main() {
	fmt.Println(hasError([]byte("disk error: full")))
	fmt.Println(joinWords([]string{"я", "учу", "Go"}, " "))
	fmt.Println(joinWords([]string{"Go"}, ", "))
	fmt.Println(joinWords([]string{}, ", "))
}
