// Package saf reaches files on Android through the Storage Access Framework (research R8).
//
// A vault location on Android is a document URI inside a folder the user granted:
// content://<authority>/tree/<folder id>/document/<document id>. The text functions in this file
// build and read those URIs and build on every platform, so they are tested on desktop; the calls
// into Android are in saf_android.go.
package saf

import (
	"errors"
	"net/url"
	"strings"
)

// LocalAuthority is Android's own storage provider: internal storage and SD cards. For now it is
// the only provider Sandi saves to (FR-002a): its document ids are paths, "primary:Documents/x".
const LocalAuthority = "com.android.externalstorage.documents"

// ErrNotLocal: the folder is not on the device's own storage.
var ErrNotLocal = errors.New("saf: folder is not on this device")

// Place is a parsed location. Doc is empty for a folder URI as the folder picker returns it.
type Place struct {
	Authority string
	Tree      string
	Doc       string
}

// Parse reads a content:// tree or document-in-tree URI.
func Parse(loc string) (Place, bool) {
	u, err := url.Parse(loc)
	if err != nil || u.Scheme != "content" || u.Host == "" {
		return Place{}, false
	}
	seg := strings.Split(strings.TrimPrefix(u.EscapedPath(), "/"), "/")
	if len(seg) != 2 && len(seg) != 4 || seg[0] != "tree" || len(seg) == 4 && seg[2] != "document" {
		return Place{}, false
	}
	p := Place{Authority: u.Host}
	if p.Tree, err = url.PathUnescape(seg[1]); err != nil || p.Tree == "" {
		return Place{}, false
	}
	if len(seg) == 4 {
		if p.Doc, err = url.PathUnescape(seg[3]); err != nil || p.Doc == "" {
			return Place{}, false
		}
	}
	return p, true
}

// ParseDocument returns the document id of a single picked document on the device's own storage. A
// document inside a granted folder is not one: it belongs to that folder's access.
func ParseDocument(loc string) (string, bool) {
	u, err := url.Parse(loc)
	if err != nil || u.Scheme != "content" || u.Host != LocalAuthority || u.RawQuery != "" || u.Fragment != "" {
		return "", false
	}
	id, found := strings.CutPrefix(u.EscapedPath(), "/document/")
	if !found || strings.Contains(id, "/") {
		return "", false
	}
	id, err = url.PathUnescape(id)
	return id, err == nil && strings.Contains(id, ":") && !strings.HasSuffix(id, ":")
}

// PickedFolder reports whether loc is a folder on the device's own storage, as the folder picker returns it.
func PickedFolder(loc string) bool {
	p, ok := Parse(loc)
	return ok && p.Authority == LocalAuthority && p.Doc == ""
}

// SameDocument reports whether two locations in one granted folder name the same document.
func SameDocument(a, b string) bool {
	p, ok := Parse(a)
	q, also := Parse(b)
	return ok && also && p == q && p.Doc != ""
}

// String writes the URI the way Android's DocumentsContract builds it.
func (p Place) String() string {
	s := "content://" + p.Authority + "/tree/" + encode(p.Tree)
	if p.Doc != "" {
		s += "/document/" + encode(p.Doc)
	}
	return s
}

// Child is the location of a file called name in the folder the user picked.
func Child(folder, name string) (string, error) {
	p, ok := Parse(folder)
	if !ok || name == "" || strings.Contains(name, "/") {
		return "", errors.New("saf: not a folder location")
	}
	if p.Authority != LocalAuthority {
		return "", ErrNotLocal
	}
	dir := p.Doc
	if dir == "" {
		dir = p.Tree
	}
	return Place{Authority: p.Authority, Tree: p.Tree, Doc: join(dir, name)}.String(), nil
}

// Sibling is another file in the same folder as loc.
func Sibling(loc, name string) string {
	p, ok := Parse(loc)
	if !ok || p.Doc == "" {
		return ""
	}
	dir := p.Doc[:strings.LastIndexAny(p.Doc, ":/")+1]
	return Place{Authority: p.Authority, Tree: p.Tree, Doc: join(strings.TrimSuffix(dir, "/"), name)}.String()
}

// Name is the file name of a location.
func Name(loc string) string {
	p, ok := Parse(loc)
	if !ok || p.Doc == "" {
		return ""
	}
	return p.Doc[strings.LastIndexAny(p.Doc, ":/")+1:]
}

// Parent is the folder that holds loc, as a document-in-tree URI.
func Parent(loc string) string {
	p, ok := Parse(loc)
	if !ok || p.Doc == "" {
		return ""
	}
	dir := strings.TrimSuffix(p.Doc[:strings.LastIndexAny(p.Doc, ":/")+1], "/")
	return Place{Authority: p.Authority, Tree: p.Tree, Doc: dir}.String()
}

// Readable is where loc is, as a file manager shows it (FR-003a): "Internal storage › Documents ›
// Passwords.sandi". A location from another provider shows only its last part.
func Readable(loc string) string {
	p, ok := Parse(loc)
	if !ok {
		return loc
	}
	id := p.Doc
	if id == "" {
		id = p.Tree
	}
	if p.Authority != LocalAuthority {
		return id[strings.LastIndexAny(id, ":/")+1:]
	}
	volume, path, _ := strings.Cut(id, ":")
	parts := []string{"SD card"}
	switch volume {
	case "primary":
		parts = []string{"Internal storage"}
	case "home":
		parts = []string{"Internal storage", "Documents"}
	}
	for _, s := range strings.Split(path, "/") {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " › ")
}
