package ui

import (
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2/container"

	"github.com/herryg91/sandi/internal/domain/vault"
)

// Settings changes auto-lock, the clipboard time and the generator defaults. They are saved in the
// vault, so they travel with it to every device (Story 7).
func (a *App) Settings() {
	a.wipe()
	a.pane, a.shown = nil, nil
	s, err := a.cases.Setting.Settings(a.ctx)
	if err != nil {
		a.showPane(NewText(TextError, message(err)).Wrap())
		return
	}
	autoLock := NewEntry("")
	autoLock.SetText(strconv.Itoa(int(s.AutoLock / time.Minute)))
	clip := NewEntry("")
	clip.SetText(strconv.Itoa(int(s.ClipboardClear / time.Second)))
	length := NewEntry("")
	length.SetText(strconv.Itoa(s.Generator.Length))
	upper := NewChip("A–Z", s.Generator.Upper, nil)
	lower := NewChip("a–z", s.Generator.Lower, nil)
	digits := NewChip("0–9", s.Generator.Digits, nil)
	symbols := NewChip("!@#", s.Generator.Symbols, nil)
	errL := NewText(TextError, "").Wrap()
	save := NewButton("Save", ButtonKey, func() {
		// A field that is not a number reads as 0, which the range check refuses with its message.
		minutes, _ := strconv.Atoi(strings.TrimSpace(autoLock.Text))
		seconds, _ := strconv.Atoi(strings.TrimSpace(clip.Text))
		n, _ := strconv.Atoi(strings.TrimSpace(length.Text))
		msg, kept := a.saved(a.cases.Setting.UpdateSettings(a.ctx, vault.Settings{
			AutoLock:       time.Duration(minutes) * time.Minute,
			ClipboardClear: time.Duration(seconds) * time.Second,
			Generator:      vault.GeneratorSettings{Length: n, Upper: upper.On, Lower: lower.On, Digits: digits.On, Symbols: symbols.On},
		}))
		if !kept {
			errL.SetText(msg)
			return
		}
		a.Main()
		if msg != "" {
			a.notify("Not saved", msg)
		}
	})
	panel := container.New(column{gap: space4},
		NewText(TextTitle, "Settings"),
		NewField("Vault file", NewText(TextPath, shortPath(a.loc)).Wrap()),
		NewField("Auto-lock after (1–60 minutes)", NewInput(autoLock, nil, NewText(TextMuted, "min"))),
		NewField("Clear clipboard after (10–30 seconds)", NewInput(clip, nil, NewText(TextMuted, "s"))),
		NewField("Generator default length (8–128)", NewInput(length, nil, nil)),
		NewField("Generator default characters", container.New(row{gap: space2}, upper, lower, digits, symbols)),
		NewText(TextCaption, "Saved inside the encrypted vault: the same on every device.").Wrap(),
		errL,
		container.New(row{gap: space3}, save, NewButton("Cancel", ButtonDefault, a.Main)),
	)
	body := NewPage(container.New(capped{width: 440}, panel))
	a.show(tok.ground, container.New(column{gap: 14, grow: body}, a.topBar(), body))
}
