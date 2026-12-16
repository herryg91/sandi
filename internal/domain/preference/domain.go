// Package preference is the domain of device-local settings outside the vault: today only the last vault's location.
package preference

// IPreference stores locations as plain strings so this domain never imports vault (Principle VIII).
type IPreference interface {
	LastVault() (string, bool)
	SetLastVault(loc string) error
}

type preference struct {
	repo IRepositoryPreference
}

func New(repo IRepositoryPreference) IPreference {
	return &preference{repo: repo}
}
