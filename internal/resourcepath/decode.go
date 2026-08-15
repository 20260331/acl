package resourcepath

import "net/url"

func Decode(value string) (string, error) {
	return url.PathUnescape(value)
}
