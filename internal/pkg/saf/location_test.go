package saf

import "testing"

const docs = "content://com.android.externalstorage.documents/tree/primary%3ADocuments"

func TestChild(t *testing.T) {
	for _, c := range []struct{ folder, name, want string }{
		{docs, "Passwords.sandi", docs + "/document/primary%3ADocuments%2FPasswords.sandi"},
		{"content://com.android.externalstorage.documents/tree/primary%3A", "a b.sandi",
			"content://com.android.externalstorage.documents/tree/primary%3A/document/primary%3Aa%20b.sandi"},
		{docs + "/document/primary%3ADocuments%2FSandi", "v.sandi", docs + "/document/primary%3ADocuments%2FSandi%2Fv.sandi"},
	} {
		got, err := Child(c.folder, c.name)
		if err != nil || got != c.want {
			t.Errorf("Child(%q, %q) = %q, %v; want %q", c.folder, c.name, got, err, c.want)
		}
	}
	if _, err := Child("content://com.dropbox.product.android.dbapp.document_provider.documents/tree/abc", "v.sandi"); err != ErrNotLocal {
		t.Errorf("Dropbox folder: err = %v, want ErrNotLocal", err)
	}
	if _, err := Child(docs, "a/b"); err == nil {
		t.Error("a name with a slash was accepted")
	}
}

func TestSiblingNameParent(t *testing.T) {
	loc, _ := Child(docs, "Passwords.sandi")
	if got := Name(loc); got != "Passwords.sandi" {
		t.Errorf("Name = %q", got)
	}
	want := docs + "/document/primary%3ADocuments%2FPasswords%20(conflict).sandi"
	if got := Sibling(loc, "Passwords (conflict).sandi"); got != want {
		t.Errorf("Sibling = %q, want %q", got, want)
	}
	if got := Parent(loc); got != docs+"/document/primary%3ADocuments" {
		t.Errorf("Parent = %q", got)
	}
	root, _ := Child("content://com.android.externalstorage.documents/tree/primary%3A", "v.sandi")
	if got := Sibling(root, "v.sandi.tmp"); got != "content://com.android.externalstorage.documents/tree/primary%3A/document/primary%3Av.sandi.tmp" {
		t.Errorf("Sibling at the root = %q", got)
	}
	if got := Parent(root); got != "content://com.android.externalstorage.documents/tree/primary%3A/document/primary%3A" {
		t.Errorf("Parent at the root = %q", got)
	}
}

func TestParseRoundTrip(t *testing.T) {
	loc, _ := Child(docs, "Kata sandi ü (1).sandi")
	p, ok := Parse(loc)
	if !ok || p.Doc != "primary:Documents/Kata sandi ü (1).sandi" || p.String() != loc {
		t.Errorf("Parse(%q) = %+v, %v", loc, p, ok)
	}
	for _, bad := range []string{"", "file:///x", "content://a/document/x", "content://a/tree/x/child/y"} {
		if _, ok := Parse(bad); ok {
			t.Errorf("Parse(%q) accepted", bad)
		}
	}
}

func TestReadable(t *testing.T) {
	loc, _ := Child(docs, "Passwords.sandi")
	for _, c := range []struct{ loc, want string }{
		{loc, "Internal storage › Documents › Passwords.sandi"},
		{docs, "Internal storage › Documents"},
		{"content://com.android.externalstorage.documents/tree/1A2B-3C4D%3AVault/document/1A2B-3C4D%3AVault%2Fv.sandi", "SD card › Vault › v.sandi"},
		{"content://com.android.externalstorage.documents/tree/home%3A/document/home%3Av.sandi", "Internal storage › Documents › v.sandi"},
	} {
		if got := Readable(c.loc); got != c.want {
			t.Errorf("Readable(%q) = %q, want %q", c.loc, got, c.want)
		}
	}
}

func TestDriveVaultLocation(t *testing.T) {
	// The tree ID may contain punctuation which is meaningful in local paths.
	const tree = "content://com.google.android.apps.docs.storage/tree/acc%3D1%3Bdoc%3Dx%3Ay%2Fz"
	const name = "Casa #1 % 演.2027.sandi"
	loc, err := Child(tree, name)
	if err != nil {
		t.Fatal(err)
	}
	p, ok := Parse(loc)
	if !ok || p.Tree != "acc=1;doc=x:y/z" || p.Doc != "" || p.Vault != name || p.String() != loc || Name(loc) != name {
		t.Fatalf("bad logical location %q: %+v", loc, p)
	}
	if got := Parent(loc); got != tree+"/document/acc%3D1%3Bdoc%3Dx%3Ay%2Fz" {
		t.Fatal(got)
	}
	sibling := Sibling(loc, name+".bak")
	if Name(sibling) != name+".bak" || Parent(sibling) != Parent(loc) {
		t.Fatal(sibling)
	}
	if got := Readable(loc); got != "Google Drive › "+name {
		t.Fatal(got)
	}
	driveLabels.Store(p.Tree, "My vaults")
	defer driveLabels.Delete(p.Tree)
	if got := Readable(tree); got != "Google Drive › My vaults" {
		t.Fatal(got)
	}
	if got := Readable(loc); got != "Google Drive › My vaults › "+name {
		t.Fatal(got)
	}
	if PickedFolder(tree) || SameDocument(loc, loc) {
		t.Fatal("Drive vault treated as a local transfer or physical document")
	}
	if _, err := Child(tree+"/document/other", name); err == nil {
		t.Fatal("accepted an unrelated document")
	}
	for _, bad := range []string{tree + "/vault/a%2Fb", tree + "/vault/", docs + "/vault/a", tree + "?query=1", tree + "#fragment"} {
		if _, ok := Parse(bad); ok {
			t.Errorf("accepted %s", bad)
		}
	}
}
