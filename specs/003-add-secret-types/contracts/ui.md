# Desktop and Android UI contract

[Approved mockup](../mockups/requirements.html) · [Operations](operations.md) · [Stories](../spec.md)

## Form and retrieval

| Type | Fields after Title and Type | List | Details |
| --- | --- | --- | --- |
| Login (default) | Optional Website / Application, Username / ID, Password. Put Show and Generate together at the right edge inside Password. | Key and title. Copy password only when present. | Show the existing username, password and website actions. Keep missing-field states. |
| Secret Text | Required masked multiline Secret text. Show toggles current draft. Hint “Enter adds a line · 64 KB maximum”. | Text lines and title. Copy all text directly. | Mask, Reveal / Hide, Copy. Scroll long content without changing it. |
| Secret File | “File · 1 byte to 256 KB”, Upload file. After selection display leaf name, size and Upload new file. | Folded page and title. No Copy. | Name, size and Download. No preview, Copy, Reveal or Generate. |

- Start **Add entry** with Title, followed by Type, the selected fields and Notes.
  Use a fixed type on Edit. Use the existing desktop split view and Android
  single-screen navigation. Show Cancel and Save. Prevent submission until
  required fields are valid. Prevent repeated taps while an action is pending.
- Ask before discarding type-specific input. Confirm keeps title and notes,
  wipes hidden fields and clears staged files. Decline preserves the original
  selection and values. Opening an edit never reveals the stored secret.
  Leaving replacement empty keeps the current secret. Deletion uses the
  existing entry-title confirmation and does not touch source or downloaded files.
- Rejected uploads leave the latest valid selection visible and eligible for
  Save when the other fields are valid. For an oversized replacement show
  “File exceeds the 256 KB limit. Your previous selection is unchanged.”
  With no staged file, preserve the saved file on edit. On add, ask for a
  smaller file and disable Save until a valid selection exists.
- Search by title and login fields only. Never append a type subtitle under a
  row. Include type in the row's accessible name and details. Rebind icon,
  accessible name, enabled actions and callback ID together on recycled rows.
  Icon actions need keyboard focus, hover/focus hints and accessible names
  such as Show, Hide, Generate and Copy password. Keep 44-unit minimum targets.
  Expose only visible rows to assistive technology. Test native navigation
  and lock teardown with VoiceOver, Narrator, Orca and TalkBack.
- Apply the app's KB convention of 1,024 bytes. For partial KB show the
  exact count as well, for example “0.5 KB (512 bytes)”. Use “< 0.01 KB”
  plus the exact count below that display precision. Reject before rounding.
  Explain a whole-vault failure separately from an entry limit.

## Secure text handling

Enter in Secret Text inserts LF. Preserve pasted line endings as received,
tabs, Unicode, blank lines and trailing whitespace. Wrap visually only. Avoid
widget auto-trim, default submit, rich-text parsing and per-character widgets.
Keep copy and cut shortcuts, context menus and accessibility text extraction
from bypassing the approved copy action. Disable suggestions, autocorrect and
personalized learning even while visible. Keep Android secure-window protection.

Use the existing short-login display and a separate bounded multiline viewport.
Unmask only on explicit request. On hide, navigation, type discard, save, cancel
or lock clear exposed text as applicable, undo history, selections and cached
rendered runs. Retain the still-active draft on Hide. Reject stale UI updates.
Report clipboard failure instead of claiming an exact copy when the platform
cannot represent the supplied text.

### Unavoidable string boundaries

Extend the [existing register](../../../docs/howitwork/sealing.md#copies-outside-sandis-control).
Keep application-owned secrets in byte buffers and wipe them on success and
error. External toolkit and OS string lifetime cannot be guaranteed.

| Boundary | Allowed copy and cleanup |
| --- | --- |
| S1 | Master input in Fyne and Android IME for creation, unlock and fresh Download verification. Clear the widget immediately on submit, cancel or lock. |
| S2–S4 | Login editor, generated value, multiline editor, input events, paste, undo state and visible Fyne text runs. Clear widgets and discard renderer and editor references. Generate remains Login-only. |
| S5 | Notes input and display. Clear view buffers after binding. |
| S6 | Fyne clipboard SetContent / Content and Android ClipData and Java strings. Never retain immutable copies in application state. Clear temporary bytes. |
| S7 | System picker and filesystem name strings, Android display-name queries, filename labels and editable download suggestion. Limit to the active operation or unlocked view. Do not store full source paths. Binary content never becomes a string. |

Timer, lock and quit must clear the unchanged copy and preserve any replacement.
Keep the sensitive Android flag.
On Android use a per-copy random marker in clipboard metadata and a matching
generation. Compare available text in constant time while it is retained for
the live timer. On lock wipe the comparison buffer. If inspection is denied,
preserve only the marker and overdue status in memory. Recheck at the next
permitted focus even when the vault is locked. This is cleanup after a
failure. A marker alone cannot establish unchanged content. Never clear an
unverified clip. Prove timely clearing and replacement protection with the
[device checks](../quickstart.md#android-clipboard-feasibility) before
enabling the copy path. A late cleanup still blocks release.

## Confirmations

**Upgrade this vault?** Explain that older Sandi versions cannot open the
updated vault and an independent encrypted copy will be retained. Offer
**Cancel** and **Upgrade and save**. For a new conflict copy explain that
the source stays as it is. No implicit approval from opening, editing or backup.

**Unable to upgrade this vault** When safe replacement is unavailable,
show “This location doesn't support safe vault upgrades. You can save an
upgraded copy in another location. Your original vault will remain unchanged.”
Explain that older versions cannot open the new copy. For a same-version
save use “Unable to save this vault” and omit upgrade language.
Offer **Cancel** and **Save as a copy**. Use the vault picker to choose a
different folder and confirm a new name. Follow the [copy contract](operations.md#save-as-a-copy)
even without a conflict. Return to the draft on cancel or failure while unlocked.

**Download file?** Warn “Anyone with access to this copy can read it without
your vault password.” Require fresh master input before folder selection.
Show the proposed leaf name, let the user change it, then require explicit
**Download** confirmation. Cancel through the last confirmation creates
nothing. A failed attempt cannot reuse the approval. Never include the name
in transient feedback, alerts outside the secure window or error strings.
If cleanup cannot be verified, wait for the next safe foreground view and
show “A file may remain. Check the destination before trying again.”

**Lock while away** Apply the existing background grace before rendering any
picker response. Clear both panes, dismiss the editor and dialogs, invalidate
pending approvals and show only the existing generic discarded-change notice
on the next unlock when changes were lost.
