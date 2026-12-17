package app

import (
	"bytes"
	"strconv"
	"strings"
)

func ParseVersion(s string) [3]int {
	var v [3]int
	parts := strings.Split(strings.TrimSpace(strings.TrimPrefix(s, "v")), ".")
	for i := 0; i < len(parts) && i < 3; i++ {
		digits := ""
		for _, ch := range parts[i] {
			if ch < '0' || ch > '9' {
				break
			}
			digits += string(ch)
		}
		v[i], _ = strconv.Atoi(digits)
	}
	return v
}

func CompareVersions(a, b string) int {
	va, vb := ParseVersion(a), ParseVersion(b)
	for i := 0; i < 3; i++ {
		if va[i] != vb[i] {
			if va[i] < vb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func CleanVersion(data []byte) string {
	var sb strings.Builder
	for _, c := range data {
		if (c >= '0' && c <= '9') || c == '.' {
			sb.WriteByte(c)
		}
		if sb.Len() >= 24 {
			break
		}
	}
	return sb.String()
}

func FindVersionMark(data []byte) string {
	key := []byte("KBVERSION:")
	off := 0
	for {
		i := bytes.Index(data[off:], key)
		if i < 0 {
			return ""
		}
		p := off + i + len(key)
		if p < len(data) && data[p] >= '0' && data[p] <= '9' {
			end := p
			for end < len(data) && end-p < 24 && data[end] != ':' {
				end++
			}
			if end < len(data) && data[end] == ':' {
				return string(data[p:end])
			}
		}
		off = p
	}
}
