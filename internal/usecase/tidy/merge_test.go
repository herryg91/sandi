package tidy_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/usecase/tidy"
)

type fakeMergeVault struct {
	vault.IVault
	keep            vault.ID
	items           []vault.ID
	touched, merged bool
}

func (f *fakeMergeVault) Touch() { f.touched = true }
func (f *fakeMergeVault) PlanMerge(keep vault.ID, items []vault.ID) (vault.MergePlan, error) {
	f.keep, f.items = keep, items
	return vault.MergePlan{Keep: keep, Title: "Kept item"}, nil
}
func (f *fakeMergeVault) MergeItems(_ context.Context, keep vault.ID, items []vault.ID) (vault.SaveOutcome, error) {
	f.keep, f.items, f.merged = keep, items, true
	return vault.SaveOutcome{Item: vault.ItemSummary{ID: keep}}, nil
}

func TestMergeUsesSameSelectionAsPreview(t *testing.T) {
	f := &fakeMergeVault{}
	u := tidy.New(f)
	ids := []vault.ID{{1}, {2}}
	if plan, err := u.PlanMerge(context.Background(), ids[0], ids); err != nil || plan.Keep != ids[0] ||
		!f.touched || !reflect.DeepEqual(f.items, ids) || f.merged {
		t.Fatalf("preview: %+v %v", plan, err)
	}
	if out, err := u.MergeItems(context.Background(), ids[0], ids); err != nil || !f.merged ||
		!reflect.DeepEqual(f.items, ids) || out.Item.ID != ids[0] {
		t.Fatalf("merge: %+v %v", out, err)
	}
}
