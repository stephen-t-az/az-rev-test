package shipping

import "strings"

// TrackingID returns the segment after the last "/" of a carrier tracking
// URL, or the whole input when it has no "/". strings.LastIndex returns -1
// for no match, so s[i+1:] is s[0:] and never out of range.
func TrackingID(s string) string {
	i := strings.LastIndex(s, "/")
	return s[i+1:]
}
