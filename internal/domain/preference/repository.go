package preference

// IRepositoryPreference is the device's small key-value store (Fyne Preferences, research R16).
type IRepositoryPreference interface {
	Get(key string) (string, bool)
	Set(key, value string) error
}
