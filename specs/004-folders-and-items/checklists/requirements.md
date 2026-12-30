# Specification Quality Checklist: Folders and items with several credentials

**Purpose** Validate specification completeness and quality before planning.

**Created** 2026-12-30 · **Feature** [Folders and credentials](../spec.md)

## Content Quality

- [x] No implementation details (languages, frameworks, APIs)
- [x] Focused on user value and business needs
- [x] Written for non-technical stakeholders
- [x] All mandatory sections completed

## Requirement Completeness

- [x] No [NEEDS CLARIFICATION] markers remain
- [x] Requirements are testable and unambiguous
- [x] Success criteria are measurable
- [x] Success criteria are technology-agnostic (no implementation details)
- [x] All acceptance scenarios are defined
- [x] Edge cases are identified
- [x] Scope is clearly bounded
- [x] Dependencies and assumptions identified

## Feature Readiness

- [x] All functional requirements have clear acceptance criteria
- [x] User scenarios cover primary flows
- [x] Feature meets measurable outcomes defined in Success Criteria
- [x] No implementation details leak into specification

## Notes

- Items marked incomplete require spec updates before `$speckit-clarify` or `$speckit-plan`.
- All 16 checks pass. No clarification markers were needed: the owner settled the open points while trying the mockups.
- Owner decisions · Optional folders with one level. Several named credentials in one item, of the three existing types. URL, folder and notes
  belong to the item, and so will tags. Closed rows in the list. One credential on screen at a time. A choice when a folder is deleted.
- Items and credentials have the same four actions (FR-002, FR-004, FR-006 to FR-008). The owner first wanted one credential in a new item, then
  chose to allow several at once. FR-014 therefore lets the Add item form hold several new secrets, with one readable.
- The owner found a plain Edit unclear, and out of place above the other buttons. FR-007 names the buttons and gives them one place.
  With one credential, Edit item would have changed the credential too, so FR-009 uses Edit and Delete there.
- The owner asked for a URL that starts with http:// or https:// instead of Website / Application, and for the upgrade to remove anything else.
  FR-024 lists the removed text first, because it is the user's data, and repairs an address that only lacks https://.
- The owner found it inconsistent that the URL and notes were missing on the page of a credential. FR-013 now starts every page the same way.
- The words are item and credential, chosen by the owner: one item holds several credentials. The previous release
  says entry, so FR-026 renames it.
- The owner chose one rule for older vaults: the first saved change asks for the upgrade (FR-023). Writing three formats, and checking on every
  save which one still fits, would have put the most complexity where mistakes cost the most.
- The owner first kept today's silent discard, then chose a question when something would be lost (FR-010), because one form can now hold
  several secrets.
- Chosen without asking, open to change: 20 credentials per item and 100 folders.
- The owner accepted that Android copies a one-line Secret Text and clears it as it clears a password, without looking at the clipboard.
  The implementation must update the clipboard page and the threat model.
- Constitution review · I–VI cover offline use, one encrypted file, encrypted folder and credential names,
  explicit upgrade with a kept copy, and masking. VII–IX are gates for the plan and the implementation.
  X is met by the mockups, the user flows and the screen flow. The locked and unlocked states do not
  change, so there is no new vault state diagram. XI: English, fictional data only.
