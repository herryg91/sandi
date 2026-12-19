package filestore

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
)

const backupCandidates = 100

var backupName = regexp.MustCompile(`^Sandi-[0-9]{4}-[0-9]{2}-[0-9]{2}-[0-9]{4}\.sandi$`)

func backupCandidate(name string, attempt int) string {
	if attempt == 0 {
		return name
	}
	return strings.TrimSuffix(name, ".sandi") + " (" + strconv.Itoa(attempt+1) + ").sandi"
}

func randomBackupID() string {
	var data [16]byte
	rand.Read(data[:])
	return hex.EncodeToString(data[:])
}
