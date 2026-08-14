package tool

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
)

func VersionIncrement(version string) string {
	split := strings.Split(version, ".")
	if len(split) <= 1 {
		return "1.0"
	}
	numStr := split[1]
	num, err := strconv.Atoi(numStr)
	if err != nil {
		return "1.0"
	}
	num++
	return split[0] + "." + strconv.Itoa(num)
}

func Struct2Toml(obj any) (string, error) {

	var buf bytes.Buffer

	encoder := toml.NewEncoder(&buf)
	encoder.Indent = "  "

	err := encoder.Encode(obj)
	if err != nil {
		return "", err
	}
	return buf.String(), nil
}

func HashValue(src string) string {
	hash := crc32.ChecksumIEEE([]byte(src))
	return strconv.Itoa(int(hash))
}

func GetLatestVersion(versions []string) string {
	sort.Slice(versions, func(i, j int) bool {
		return CompareTagVersions(versions[i], versions[j])
	})

	latestVersion := "v0.0.0"
	if len(versions) > 0 {
		latestVersion = versions[0]
	}
	return latestVersion
}

func SplitByLastDot(s string) (string, string) {

	idx := strings.LastIndex(s, ".")
	if idx == -1 {

		return "", s
	}

	return s[:idx], s[idx+1:]
}

func GetNextTagVersion(versions []string) string {
	latestVersion := GetLatestVersion(versions)

	parts := strings.Split(strings.TrimPrefix(latestVersion, "v"), ".")
	if len(parts) < 3 {
		return "v0.1.0"
	}

	major, _ := strconv.Atoi(parts[0])
	minor, _ := strconv.Atoi(parts[1])
	patch, _ := strconv.Atoi(parts[2])

	patch++

	return fmt.Sprintf("v%d.%d.%d", major, minor, patch)
}

func CompareTagVersions(version1, version2 string) bool {

	v1Parts := strings.Split(strings.TrimPrefix(version1, "v"), ".")
	v2Parts := strings.Split(strings.TrimPrefix(version2, "v"), ".")

	v1Major, _ := strconv.Atoi(v1Parts[0])
	v1Minor, _ := strconv.Atoi(v1Parts[1])
	v1Patch, _ := strconv.Atoi(v1Parts[2])

	v2Major, _ := strconv.Atoi(v2Parts[0])
	v2Minor, _ := strconv.Atoi(v2Parts[1])
	v2Patch, _ := strconv.Atoi(v2Parts[2])

	if v1Major > v2Major {
		return true
	} else if v1Major < v2Major {
		return false
	} else if v1Minor > v2Minor {
		return true
	} else if v1Minor < v2Minor {
		return false
	} else if v1Patch > v2Patch {
		return true
	} else if v1Patch < v2Patch {
		return false
	}
	return false
}

func ToSnakeCase(s string) string {

	re := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	normalized := re.ReplaceAllString(s, "_")

	re = regexp.MustCompile(`_+`)
	cleaned := re.ReplaceAllString(normalized, "_")
	cleaned = strings.Trim(cleaned, "_")

	var builder strings.Builder
	lastIndex := 0
	for i, r := range cleaned {
		if i > 0 && unicode.IsUpper(r) {
			if lastIndex < i {
				builder.WriteString(strings.ToLower(cleaned[lastIndex:i]))
				builder.WriteByte('_')
			}
			lastIndex = i
		}
	}
	builder.WriteString(strings.ToLower(cleaned[lastIndex:]))

	return strings.ToLower(builder.String())
}

func splitWords(s string) []string {

	re := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	normalized := re.ReplaceAllString(s, "${1}_${2}")

	re = regexp.MustCompile(`[^a-zA-Z0-9]+`)
	return re.Split(normalized, -1)
}
