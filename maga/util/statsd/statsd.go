package statsd

import "strings"

func StatsdKey(key string) string {
	key = strings.ReplaceAll(key, ".", "_")
	return strings.ReplaceAll(key, ":", ".")
}
