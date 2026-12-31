# BottomBar

The actions of a page or a form. It stays at the bottom while the page scrolls.

- **Consumer provides**: one or two buttons with their handlers.
- Names say what they act on. An item with one credential: "Edit", "Delete". An item with several: "Edit item", "Delete item". One of
  its credentials: "Edit credential", "Delete credential". A form: "Save" (`key`) and "Cancel".
- Do: put every action on the item or the credential here, so that Edit and Delete are always in one place.
- Don't: put Reveal, Copy or Download here; they belong to their field. Don't fill Delete with `danger` before the confirm step.
- Fyne: `bottomBar(...)` as the bottom of the pane, outside its scroll.
