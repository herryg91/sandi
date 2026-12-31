package safekeeping

import "github.com/herryg91/sandi/internal/domain/vault"

// itemView opens the notes of item for its page, and no other secret.
func (u *usecase) itemView(item vault.Item) (vault.ItemView, error) {
	notes, err := u.vault.Reveal(item.ID, vault.SecretNotes)
	if err != nil {
		return vault.ItemView{}, err
	}
	return vault.ItemView{Summary: item.Summary(), Notes: notes, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}, nil
}
