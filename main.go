// Sandi is an offline password manager: one master password, one encrypted vault file.
//
// main.go only wires the layers, in this order: netguard → hardening → repositories → domains →
// usecases → ui (docs/CONVENTIONS.md). It is the one file allowed to use fmt and log.
package main

import (
	"log"

	"fyne.io/fyne/v2/app"

	"github.com/herryg91/sandi/internal/domain/preference"
	"github.com/herryg91/sandi/internal/domain/preference/repository/preference_repository"
	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/domain/vault/repository/vault_repository"
	"github.com/herryg91/sandi/internal/pkg/hardening"
	"github.com/herryg91/sandi/internal/pkg/netguard"
	"github.com/herryg91/sandi/internal/pkg/syslock"
	"github.com/herryg91/sandi/internal/ui"
	"github.com/herryg91/sandi/internal/usecase/access"
	"github.com/herryg91/sandi/internal/usecase/backup"
	"github.com/herryg91/sandi/internal/usecase/safekeeping"
	"github.com/herryg91/sandi/internal/usecase/setting"
	"github.com/herryg91/sandi/internal/usecase/tidy"
	"github.com/herryg91/sandi/internal/usecase/transfer"
)

func main() {
	// Principle I: the HTTP client in the dependency tree refuses every request.
	netguard.Install()
	// R21: no core dumps, no debugger attach from the same user. Best effort; the app still runs.
	if err := hardening.Apply(); err != nil {
		log.Printf("process hardening is not complete: %v", err)
	}

	fa := app.NewWithID("io.github.herryg91.sandi")

	vaultRepo := vault_repository.New(newStore(), newFiles())
	prefRepo := preference_repository.New(fa.Preferences())

	vaultDomain := vault.New(vaultRepo)
	prefDomain := preference.New(prefRepo)

	clip := newClipboard(fa)

	ui.Run(fa, ui.Cases{
		Access:              access.New(vaultDomain, prefDomain, clip),
		Safekeeping:         safekeeping.New(vaultDomain, prefDomain, clip),
		Setting:             setting.New(vaultDomain),
		Backup:              backup.New(vaultDomain),
		Transfer:            transfer.New(vaultDomain),
		Tidy:                tidy.New(vaultDomain),
		Watcher:             syslock.New(),
		CleanupBackupShares: cleanupBackupShares,
		Version:             appVersion(fyneApp),
	})
}
