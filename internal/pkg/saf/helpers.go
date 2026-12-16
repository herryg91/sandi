package saf

import "strings"

// encode escapes like android.net.Uri.encode: everything but letters, digits and _-!.~'()*.
func encode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("_-!.~'()*", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// join puts a name under a local-storage document id: "primary:" + name at the root of a volume,
// "primary:Documents" + "/" + name below it.
func join(dir, name string) string {
	if strings.HasSuffix(dir, ":") {
		return dir + name
	}
	return dir + "/" + name
}
