// Package saf reaches files on Android through the Storage Access Framework (research R8).
//
// A local vault location is a document URI inside a folder the user granted:
// content://<authority>/tree/<folder id>/document/<document id>. The text functions in this file
// build and read those URIs and build on every platform, so they are tested on desktop; the calls
// into Android are in saf_android.go.
package saf

import (
	"errors"
	"net/url"
	"strings"
	"sync"
)

// Local document IDs are paths. Drive IDs are opaque and can change on every save.
const (
	LocalAuthority = "com.android.externalstorage.documents"
	DriveAuthority = "com.google.android.apps.docs.storage"
)

// Folder labels are for display only. Never interpret an account or document ID as a path.
var driveLabels sync.Map // tree ID -> display name

// ErrNotLocal: the folder is not on the device's own storage.
var ErrNotLocal = errors.New("saf: folder is not on this device")

// Place is a parsed location. Doc is empty for a folder URI as the folder picker returns it.
type Place struct {
	Authority string
	Tree      string
	Doc       string
	// Vault identifies a Drive file by name inside Tree. This app-only location
	// must be resolved by listing the folder before calling Android.
	Vault string
}

// Parse reads a content:// tree or document-in-tree URI.
func Parse(loc string) (Place, bool) {
	u, err := url.Parse(loc)
	if err != nil || u.Scheme != "content" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Place{}, false
	}
	seg := strings.Split(strings.TrimPrefix(u.EscapedPath(), "/"), "/")
	if len(seg) != 2 && len(seg) != 4 || seg[0] != "tree" {
		return Place{}, false
	}
	p := Place{Authority: u.Host}
	if p.Tree, err = url.PathUnescape(seg[1]); err != nil || p.Tree == "" {
		return Place{}, false
	}
	if len(seg) == 4 {
		id, err := url.PathUnescape(seg[3])
		if err != nil || id == "" {
			return Place{}, false
		}
		switch {
		case seg[2] == "document":
			p.Doc = id
		case p.Authority == DriveAuthority && seg[2] == "vault" && !strings.ContainsAny(id, "/\x00"):
			p.Vault = id
		default:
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

// String writes a SAF URI or a logical Drive vault location.
func (p Place) String() string {
	s := "content://" + p.Authority + "/tree/" + encode(p.Tree)
	if p.Doc != "" {
		s += "/document/" + encode(p.Doc)
	} else if p.Vault != "" {
		s += "/vault/" + encode(p.Vault)
	}
	return s
}

// Child is the location of a file called name in the folder the user picked.
func Child(folder, name string) (string, error) {
	p, ok := Parse(folder)
	if !ok || p.Vault != "" || name == "" || strings.ContainsAny(name, "/\x00") {
		return "", errors.New("saf: not a folder location")
	}
	if p.Authority == DriveAuthority && (p.Doc == "" || p.Doc == p.Tree) {
		return Place{Authority: p.Authority, Tree: p.Tree, Vault: name}.String(), nil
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
	sibling, _ := Child(Parent(loc), name)
	return sibling
}

// Name is the file name of a location.
func Name(loc string) string {
	p, ok := Parse(loc)
	if p.Authority == DriveAuthority {
		return p.Vault
	}
	if !ok || p.Doc == "" {
		return ""
	}
	return p.Doc[strings.LastIndexAny(p.Doc, ":/")+1:]
}

// Parent is the folder that holds loc, as a document-in-tree URI.
func Parent(loc string) string {
	p, ok := Parse(loc)
	if p.Vault != "" {
		return Place{Authority: p.Authority, Tree: p.Tree, Doc: p.Tree}.String()
	}
	if !ok || p.Authority != LocalAuthority || p.Doc == "" {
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
	if p.Authority == DriveAuthority {
		parts := []string{"Google Drive"}
		if label, found := driveLabels.Load(p.Tree); found {
			parts = append(parts, label.(string))
		}
		if p.Vault != "" {
			parts = append(parts, p.Vault)
		}
		return strings.Join(parts, " › ")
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
