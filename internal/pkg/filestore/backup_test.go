package filestore

import "testing"

func TestBackupFilename(t *testing.T) {
	name := "Sandi-2026-12-19-1504.sandi"
	if !backupName.MatchString(name) {
		t.Fatal("valid name rejected")
	}
	for _, bad := range []string{"../" + name, "folder/" + name, name + ".tmp", "vault-name.sandi", "Sandi-2026-12-19-1504.SANDI"} {
		if backupName.MatchString(bad) {
			t.Fatalf("accepted %q", bad)
		}
	}
	if got := backupCandidate(name, 1); got != "Sandi-2026-12-19-1504 (2).sandi" {
		t.Fatalf("second candidate: %s", got)
	}
	if got := backupCandidate(name, backupCandidates-1); got != "Sandi-2026-12-19-1504 (100).sandi" {
		t.Fatalf("last candidate: %s", got)
	}
}
