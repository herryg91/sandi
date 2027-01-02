//go:build !ios

package ui

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/storage"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/pkg/apperror"
)

// vaultEntry is a folder or a file that Open vault lists.
type vaultEntry struct {
	name   string
	folder bool
}

// vaultChooser is one Open vault dialog: the folder in view, the hidden Sandi folder one click away, and Browse.
type vaultChooser struct {
	app      *App
	modal    *Modal
	shortcut string
	dir      string
	entries  []vaultEntry
	// listing counts the folders asked for, so that a late answer knows it is late.
	listing         int
	at, note, empty *Text
	sandi, up       *Button
	rows            *RowList
}

// pickVault asks for a vault file: in Sandi's own dialog when the default folder is there, else in Fyne's picker.
func (a *App) pickVault(open func(vault.Location)) {
	start, suggested, available := a.pickerStart(), newVaultParent(), false
	if suggested != nil {
		// A link is no default folder, as when a vault is created.
		if info, err := os.Lstat(suggested.Path()); err == nil && info.IsDir() {
			available, _ = storage.CanList(suggested)
		}
	}
	if start == nil || !available {
		a.browseVault(start, open)
		return
	}
	c := &vaultChooser{app: a, shortcut: suggested.Path(), dir: filepath.Clean(start.Path())}
	c.at = NewText(TextPath, shortPath(location(start))).Wrap()
	c.note, c.empty = NewText(TextError, "").Wrap(), NewText(TextMuted, "").Wrap()
	c.sandi = NewButton("Sandi folder", ButtonDefault, func() { c.visit(c.shortcut) })
	c.sandi.Icon = iconFolder
	c.up = NewIconButton(iconUp, "Parent folder", func() { c.visit(filepath.Dir(c.dir)) })
	browse := NewButton("Browse…", ButtonDefault, func() {
		c.listing++
		from, err := storage.ListerForURI(storage.NewFileURI(c.dir))
		if err != nil {
			from = a.pickerStart()
		}
		a.browseVault(from, func(loc vault.Location) {
			if a.dialog == c.modal {
				a.closeDialog()
				open(loc)
			}
		})
	})
	c.rows = NewRowList(func() int { return len(c.entries) }, func(i int, b *Button) {
		entry, path := c.entries[i], filepath.Join(c.dir, c.entries[i].name)
		b.Text, b.Icon, b.Tail = entry.name, iconFile, nil
		if entry.folder {
			b.Icon, b.Tail = iconFolder, iconNext
		}
		b.OnTapped = func() {
			switch {
			case a.dialog != c.modal:
				return
			case entry.folder:
				c.visit(path)
				return
			}
			if folder, err := storage.ListerForURI(storage.NewFileURI(filepath.Dir(path))); err == nil {
				a.lastFolder = folder
			}
			a.closeDialog()
			open(location(storage.NewFileURI(path)))
		}
	})
	height := min(320, max(144, a.Win.Canvas().Size().Height-340))
	c.modal = NewModal(a.Win,
		NewText(TextDialogTitle, "Open vault"),
		container.New(row{gap: space3}, c.sandi, browse),
		NewWell(c.at, c.up),
		container.New(sized{height: height}, c.rows, container.New(column{}, container.New(inset{space3, space3, space3, space3}, c.empty))),
		c.note,
		dialogBar(NewButton("Cancel", ButtonDefault, a.closeDialog)),
	)
	a.open(c.modal)
	c.visit(c.dir)
}

// visit shows dir once it is read, which a slow disk may take long for. A folder that cannot be read leaves the one in view.
func (c *vaultChooser) visit(dir string) {
	c.listing++
	listing := c.listing
	go func() {
		found, err := os.ReadDir(dir)
		if info, statErr := os.Lstat(dir); dir == c.shortcut && (statErr != nil || !info.IsDir()) {
			err = fs.ErrNotExist
		}
		var entries []vaultEntry
		for _, f := range found {
			if strings.HasPrefix(f.Name(), ".") {
				continue
			}
			mode := f.Type()
			if mode&fs.ModeSymlink != 0 {
				info, err := os.Stat(filepath.Join(dir, f.Name()))
				if err != nil {
					continue
				}
				mode = info.Mode()
			}
			if mode.IsDir() || mode.IsRegular() {
				entries = append(entries, vaultEntry{name: f.Name(), folder: mode.IsDir()})
			}
		}
		slices.SortFunc(entries, func(x, y vaultEntry) int {
			return strings.Compare(strings.ToLower(x.name), strings.ToLower(y.name))
		})
		fyne.Do(func() {
			if c.app.dialog != c.modal || c.listing != listing {
				return
			}
			c.note.SetText("")
			if err != nil {
				c.note.SetText(apperror.Messages[apperror.VaultFolderUnavailable])
				c.app.describe()
				return
			}
			c.dir, c.entries = dir, entries
			c.at.SetText(shortPath(location(storage.NewFileURI(dir))))
			c.empty.SetText("")
			if len(entries) == 0 {
				c.empty.SetText("Nothing to open here. Use Browse… to look elsewhere.")
			}
			c.up.Enable()
			if filepath.Dir(dir) == dir {
				c.up.Disable()
			}
			c.sandi.Selected = dir == c.shortcut
			c.sandi.Refresh()
			c.rows.Refresh()
			c.rows.ScrollToTop()
			c.app.describe()
		})
	}()
}
