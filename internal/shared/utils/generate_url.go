package utils

import (
	"crypto/rand"
	"fmt"
	"log"
	"os"
	"strings"
)

var base62Chars = []rune("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz")

func GenerateRandomSlug(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.Grow(length)
	for _, b := range bytes {
		sb.WriteRune(base62Chars[int(b)%len(base62Chars)])
	}
	return sb.String(), nil
}

func toBase62(n int64) string {
	if n == 0 {
		return string(base62Chars[0])
	}

	var buf []rune
	for n > 0 {
		buf = append(buf, base62Chars[n%62])
		n /= 62
	}

	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}

	return string(buf)
}

func ToBase62Max5(n int64) (string, error) {
	s := toBase62(n)
	if len(s) > 5 {
		return "", fmt.Errorf("slug too long: %s", s)
	}

	return s, nil
}

func BuildEvidenceURL(url string) string {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("GO_ENV")))

	var apiBase string
	if env == "prod" {
		apiBase = os.Getenv("PUBLIC_API_BASE")
	} else {
		apiBase = os.Getenv("HOST_API_DEV")
	}

	apiBase = strings.TrimRight(apiBase, "/")
	apiBase = fmt.Sprintf("%s", apiBase)

	log.Printf("GO_ENV=%q PUBLIC_API_BASE=%q finalBase=%q",
		env,
		os.Getenv("PUBLIC_API_BASE"),
		apiBase,
	)

	return fmt.Sprintf("%s/%s", apiBase, url)
}
