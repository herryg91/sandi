//go:build !android

package ui

import (
	"net/url"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// platform_desktop.go and platform_android.go hold what differs between the platforms in the UI:
// where a new vault starts, how a folder and a vault are picked, and the secure window.

// placeHint is the welcome screen's line about where the vault lives.
const placeHint = "Your vault is one encrypted file. Put it anywhere: a local folder, Google Drive, Dropbox, a USB drive."

// startFolder is the folder Create suggests: the home folder.
func startFolder() fyne.ListableURI {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	folder, _ := storage.ListerForURI(storage.NewFileURI(home))
	return folder
}

// takeFolder checks the folder picker's answer; any folder will do on desktop.
func takeFolder(_ fyne.ListableURI, err error) error { return err }

// childLocation is the location of the file name in folder.
func childLocation(folder fyne.ListableURI, name string) (vault.Location, error) {
	u, err := storage.Child(folder, name)
	if err != nil {
		return "", err
	}
	return location(u), nil
}

// pickerStart is the folder a file picker opens in: the folder last picked this session, else the
// folder of the open or last vault, else the home folder. A folder that is gone is skipped.
func (a *App) pickerStart() fyne.ListableURI {
	if a.lastFolder != nil {
		if ok, err := storage.CanList(a.lastFolder); err == nil && ok {
			return a.lastFolder
		}
	}
	if dir, ok := localFolder(a.loc); ok {
		parent := storage.NewFileURI(dir)
		if ok, err := storage.CanList(parent); err == nil && ok {
			if folder, err := storage.ListerForURI(parent); err == nil {
				return folder
			}
		}
	}
	return startFolder()
}

// localFolder is the local folder that holds a file:// location. It reads the location with
// net/url, as shortPath does: only the file store turns locations into fyne URIs (research R3).
func localFolder(loc vault.Location) (string, bool) {
	u, err := url.Parse(string(loc))
	if err != nil || u.Scheme != "file" || u.Path == "" {
		return "", false
	}
	p := u.Path
	// A Windows path arrives as /C:/dir/file.
	if len(p) > 2 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.Dir(filepath.FromSlash(p)), true
}

// pickVault asks for a vault file with the system file picker and hands its location to open.
func (a *App) pickVault(open func(vault.Location)) {
	d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		if err != nil || r == nil {
			return
		}
		u := r.URI()
		_ = r.Close()
		if parent, err := storage.Parent(u); err == nil {
			if folder, err := storage.ListerForURI(parent); err == nil {
				a.lastFolder = folder
			}
		}
		open(location(u))
	}, a.Win)
	if folder := a.pickerStart(); folder != nil {
		d.SetLocation(folder)
	}
	d.Resize(fyne.NewSize(760, 520))
	d.Show()
}

// secureWindow does nothing on desktop: screenshots are not blocked there (threat model).
func secureWindow() {}

// keyboardFor, forgetKeyboard and exactClipboard work around Fyne's Android keyboard; the desktop needs none of it.
func keyboardFor(*Entry) {}

func forgetKeyboard() {}

func exactClipboard(c fyne.Clipboard) fyne.Clipboard { return c }
