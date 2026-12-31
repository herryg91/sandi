package tests

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/herryg91/sandi/internal/domain/vault"
	"github.com/herryg91/sandi/internal/ui"
)

func TestItemList_ExpandsAndCopiesTheMatchedCredential(t *testing.T) {
	h := start(t)
	path := h.create()
	v := openCopy(t, path)
	_, err := v.AddItem(context.Background(), vault.ItemInput{Title: "Demo bank", Credentials: []vault.CredentialInput{
		{Kind: vault.KindLogin, Name: "User password", Password: []byte("sample password")},
		{Kind: vault.KindText, Name: "PIN", Text: []byte("1234")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	h.app.LockNow()
	h.unlock(master)
	h.waitShows("Demo bank")
	if h.list().Length() != 1 {
		t.Fatal("the item started expanded")
	}
	h.tap("Show the credentials of Demo bank")
	if h.list().Length() != 3 {
		t.Fatalf("expanded list has %d rows", h.list().Length())
	}
	h.tap("Copy PIN")
	if got := h.fa.Clipboard().Content(); got != "1234" {
		t.Fatalf("copied value %q", got)
	}
	h.entries()[0].SetText("demo pin")
	if h.list().Length() != 3 {
		t.Fatal("a matching credential was hidden by search")
	}
}

// The arrow closes an item that a search opened; ending the search closes what it opened, and nothing else shows more rows.
func TestItemList_ArrowClosesWhatASearchOpened(t *testing.T) {
	h, _ := startWith(t, vault.ItemInput{Title: "Demo bank", Credentials: []vault.CredentialInput{
		{Kind: vault.KindLogin, Name: "User password"}, {Kind: vault.KindText, Name: "PIN", Text: []byte("1234")},
	}})
	h.entries()[0].SetText("pin")
	h.tap("Hide the credentials of Demo bank")
	if h.list().Length() != 1 {
		t.Fatal("the arrow did not close the item")
	}
	h.tap("Show the credentials of Demo bank")
	h.entries()[0].SetText("")
	if h.list().Length() != 1 {
		t.Fatal("the item stayed open after the search")
	}
}

// Opening an item far from the one on the page leaves the list where it is.
func TestItemList_ArrowKeepsTheScrollPosition(t *testing.T) {
	var items []vault.ItemInput
	for i := range 30 {
		items = append(items, login(fmt.Sprintf("Item %02d", i), ""))
	}
	h, _ := startWith(t, append(items, vault.ItemInput{Title: "Zebra bank", Credentials: []vault.CredentialInput{
		{Kind: vault.KindText, Name: "PIN", Text: []byte("1234")}, {Kind: vault.KindText, Name: "Code", Text: []byte("5678")},
	}})...)
	h.list().Select(0)
	h.list().ScrollToBottom()
	before := h.list().GetScrollOffset()
	h.tap("Show the credentials of Zebra bank")
	if got := h.list().GetScrollOffset(); before == 0 || got != before {
		t.Errorf("the list moved from %v to %v", before, got)
	}
}

// Only an item with several credentials has a count, and every row says what it is.
func TestItemList_SpokenRows(t *testing.T) {
	h, _ := startWith(t, login("Alone", ""), vault.ItemInput{Title: "Demo bank", Credentials: []vault.CredentialInput{
		{Kind: vault.KindText, Name: "PIN", Text: []byte("1234")}, {Kind: vault.KindText, Name: "PIN", Text: []byte("5678")},
	}})
	h.tap("Show the credentials of Demo bank")
	for _, want := range []string{"Alone, Login", "Demo bank, 2 credentials", "PIN, 1 of 2, Secret Text, Demo bank", "Copy PIN, 2 of 2 of Demo bank"} {
		if !h.speaks(want) {
			t.Errorf("%q is not read out: %v", want, h.spoken())
		}
	}
	if h.shows("Demo bank, 2") {
		t.Error("the count is part of the title")
	}
}

// After scrolling, each reused row copies its own credential.
func TestItemList_ReusedRowsCopyTheirOwn(t *testing.T) {
	var items []vault.ItemInput
	for i := range 12 {
		name := fmt.Sprintf("Demo %02d", i)
		items = append(items, vault.ItemInput{Title: name, Credentials: []vault.CredentialInput{
			{Kind: vault.KindLogin, Name: "Main " + name, Password: []byte("main-" + name)}, {Kind: vault.KindText, Name: "Code " + name, Text: []byte("code-" + name)},
		}})
	}
	h, _ := startWith(t, items...)
	h.app.Win.Resize(fyne.NewSize(960, 640))
	h.entries()[0].SetText("Main")
	if h.list().Length() != 3*len(items) {
		t.Fatalf("%d rows", h.list().Length())
	}
	for _, at := range []int{0, 34, 17, 3} {
		h.list().ScrollTo(at)
		n := 0
		for _, o := range h.objects() {
			b, ok := o.(*ui.Button)
			if !ok || !strings.HasPrefix(b.AccessibilityLabel(), "Copy ") {
				continue
			}
			n++
			test.Tap(b)
			want := strings.Replace(strings.Replace(strings.TrimPrefix(b.AccessibilityLabel(), "Copy "), "Main ", "main-", 1), "Code ", "code-", 1)
			if got := h.fa.Clipboard().Content(); got != want {
				t.Errorf("%q copied %q", b.AccessibilityLabel(), got)
			}
		}
		if n < 4 {
			t.Errorf("%d rows with Copy at %d", n, at)
		}
	}
}
