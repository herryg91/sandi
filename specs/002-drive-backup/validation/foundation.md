# Shared backup foundation

Tests cover the clean unlocked session, retained settings after a failed save,
conflict and lock, late callbacks after same-path re-unlock, and a cancelled
publish retry. Repository tests compare a backup byte-for-byte with the source,
confirm the previous version survives, reject changed source bytes and exercise
locking while the read is blocked. The backup opens through the existing vault
repository with its original password.

The Fyne headless Settings tests exercise a dirty text draft, generator toggle,
ordinary folder selection and recovery when a folder disappears. The headless
driver queues UI work for the test goroutine so renderer updates and assertions
use the same thread of execution. The backup usecase tests cover delayed and
duplicate picker callbacks, unsaved drafts and terminal storage outcomes.

`go test -race ./internal/domain/vault/... ./internal/usecase/... ./internal/pkg/filestore/... ./internal/ui ./tests`
passed on macOS arm64. It covers the blocked read and cancellation at the
publication boundary, alongside existing Settings, conflict and save tests.
