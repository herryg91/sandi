package vault

import (
	"context"
	"slices"
	"time"

	"github.com/herryg91/sandi/internal/pkg/apperror"
)

func (v *vault) Credential(id ID) (Item, Credential, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.state.Open() {
		return Item{}, Credential{}, errLocked
	}
	i, j, err := v.findCredential(id)
	if err != nil {
		return Item{}, Credential{}, err
	}
	item := v.data.Items[i]
	item.Credentials = slices.Clone(item.Credentials)
	return item, item.Credentials[j], nil
}

func (v *vault) AddCredential(ctx context.Context, id ID, input CredentialInput) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	i, err := v.find(id)
	if err != nil {
		return SaveOutcome{}, err
	}
	item := v.data.Items[i]
	if len(item.Credentials) >= MaxCredentials {
		return SaveOutcome{}, apperror.New(apperror.ItemCredentialsFull, "")
	}
	c, err := v.fillCredential(Credential{Kind: input.Kind}, input)
	if err != nil {
		return SaveOutcome{}, err
	}
	item.Credentials = append(slices.Clone(item.Credentials), c)
	item.UpdatedAt = later(time.Now().UTC(), item.CreatedAt)
	next := v.data
	next.Items = slices.Clone(v.data.Items)
	next.Items[i] = item
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{
		op: SaveOperation{Vault: next}, desc: "Added " + c.Summary().Name + " to " + item.Title, from: v.state,
		item: item.Summary(), credential: c.ID, consumesFiles: input.FileDraft != 0,
	}, "")
}

func (v *vault) UpdateCredential(ctx context.Context, id ID, input CredentialInput) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	i, j, err := v.findCredential(id)
	if err != nil {
		return SaveOutcome{}, err
	}
	item := v.data.Items[i]
	c, err := v.fillCredential(item.Credentials[j], input)
	if err != nil {
		return SaveOutcome{}, err
	}
	item.Credentials = slices.Clone(item.Credentials)
	item.Credentials[j] = c
	item.UpdatedAt = later(time.Now().UTC(), item.CreatedAt)
	next := v.data
	next.Items = slices.Clone(v.data.Items)
	next.Items[i] = item
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{
		op: SaveOperation{Vault: next}, desc: "Edited " + c.Summary().Name + " in " + item.Title, from: v.state,
		item: item.Summary(), credential: id, consumesFiles: input.FileDraft != 0,
	}, "")
}

func (v *vault) DeleteCredential(ctx context.Context, id ID) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	if err := v.ready(); err != nil {
		return SaveOutcome{}, err
	}
	i, j, err := v.findCredential(id)
	if err != nil {
		return SaveOutcome{}, err
	}
	item := v.data.Items[i]
	if len(item.Credentials) == 1 {
		return SaveOutcome{}, apperror.New(apperror.ItemCredentialRequired, "")
	}
	name := item.Credentials[j].Summary().Name
	item.Credentials = slices.Delete(slices.Clone(item.Credentials), j, j+1)
	item.UpdatedAt = later(time.Now().UTC(), item.CreatedAt)
	next := v.data
	next.Items = slices.Clone(v.data.Items)
	next.Items[i] = item
	v.lastActive = time.Now()
	return v.save(ctx, pendingSave{
		op: SaveOperation{Vault: next}, desc: "Deleted " + name + " from " + item.Title, from: v.state, item: item.Summary(),
	}, "")
}
