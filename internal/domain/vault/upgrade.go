package vault

import (
	"context"
	"time"
)

func (v *vault) DecideUpgrade(ctx context.Context, id uint64, approve bool) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	req, err := v.take(id, ReasonFormat)
	if err != nil || !approve {
		return SaveOutcome{}, err
	}
	v.lastActive = time.Now()
	return v.save(ctx, req, "")
}

func (v *vault) SaveAsCopy(ctx context.Context, id uint64, to Location) (SaveOutcome, error) {
	v.saving.Lock()
	defer v.saving.Unlock()
	v.mu.Lock()
	defer v.mu.Unlock()
	req, err := v.take(id, ReasonStorage)
	if err != nil || to == "" {
		return SaveOutcome{}, err
	}
	v.lastActive = time.Now()
	req.op.Known = req.action == saveCopy
	req.action = saveElsewhere
	return v.save(ctx, req, to)
}
