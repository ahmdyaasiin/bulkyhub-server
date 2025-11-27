package common

import (
	"math/rand"
	"regexp"
	"strings"
	"time"
)

func ToSlug(s string) string {
	s = strings.ToLower(s)

	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "_", "-")

	re := regexp.MustCompile(`[^a-z0-9\-]+`)
	s = re.ReplaceAllString(s, "")

	reDash := regexp.MustCompile(`-+`)
	s = reDash.ReplaceAllString(s, "-")

	s = strings.Trim(s, "-")

	return s
}

func GenerateRandomString(length int) string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz1234567890"
	seed := rand.NewSource(time.Now().UnixNano())
	random := rand.New(seed)

	result := make([]byte, length)
	for i := range result {
		result[i] = charset[random.Intn(len(charset))]
	}

	return string(result)
}

func GenerateRandomStringLower(length int) string {
	return strings.ToLower(GenerateRandomString(length))
}

func GetFileExtension(filename string) string {
	parts := strings.Split(filename, ".")
	if len(parts) > 1 {
		return "." + parts[len(parts)-1]
	}

	return ""
}

func GetFilenameWithoutExtension(filename string) string {
	ext := GetFileExtension(filename)
	if ext != "" {
		return strings.TrimSuffix(filename, ext)
	}

	return filename
}
