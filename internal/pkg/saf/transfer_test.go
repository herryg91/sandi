package saf

import "testing"

func TestParseDocument(t *testing.T) {
	const one = "content://com.android.externalstorage.documents/document/"
	for loc, want := range map[string]string{
		one + "primary%3ADownload%2Fid_rsa":     "primary:Download/id_rsa",
		one + "1A2B-3C4D%3Akey%20%E6%BC%94.pem": "1A2B-3C4D:key 演.pem",
	} {
		if got, ok := ParseDocument(loc); !ok || got != want {
			t.Errorf("%s: %q, %v", loc, got, ok)
		}
	}
	for _, bad := range []string{
		"", "file:///sdcard/x", one, one + "primary%3A", one + "noVolume", one + "primary%3Aa/b", one + "primary%3Aa%zz",
		one + "primary%3Aa?x=1", one + "primary%3Aa#x",
		// The vault's own access, a folder, and other providers are not one picked local document.
		docs + "/document/primary%3ADocuments%2Fx", docs,
		"content://com.android.providers.downloads.documents/document/msf%3A12",
		"content://com.google.android.apps.docs.storage/document/acc%3D1%3Bdoc%3D2",
		"content://com.android.externalstorage.documents.evil/document/primary%3Ax",
	} {
		if got, ok := ParseDocument(bad); ok {
			t.Errorf("%q accepted as %q", bad, got)
		}
	}
}

func TestPickedFolder(t *testing.T) {
	for loc, want := range map[string]bool{
		docs: true,
		"content://com.android.externalstorage.documents/tree/primary%3A":             true,
		docs + "/document/primary%3ADocuments":                                        false,
		"content://com.android.providers.downloads.documents/tree/downloads":          false,
		"content://com.android.externalstorage.documents/document/primary%3ADownload": false,
		"": false,
	} {
		if got := PickedFolder(loc); got != want {
			t.Errorf("%q: %v", loc, got)
		}
	}
}

// The provider answers with the document it made: another name, folder or access is not the one asked for.
func TestSameDocument(t *testing.T) {
	want, _ := Child(docs, "id key.pem")
	if !SameDocument(want, docs+"/document/primary%3ADocuments%2Fid%20key.pem") {
		t.Error("the same document is not recognized")
	}
	for _, other := range []string{
		docs + "/document/primary%3ADocuments%2Fid%20key%20(1).pem", docs + "/document/primary%3AOther%2Fid%20key.pem",
		"content://com.android.externalstorage.documents/tree/primary%3A/document/primary%3ADocuments%2Fid%20key.pem", docs, "",
	} {
		if SameDocument(want, other) {
			t.Errorf("%q is taken for the same document", other)
		}
	}
	if SameDocument(docs, docs) {
		t.Error("a folder is taken for a document")
	}
}
