# Password generator

**Spec**: Story 4 · **Package**: `internal/pkg/passgen` · **Why**: [research R14](../../specs/001-vault-basics/research.md)

## What it does

Makes a random password from the character types you choose, with at least one character of
each type, using the system's secure random source.

## How to use it

The generator is a panel in the item form, under the password field. It stays closed until you
choose **Generate** in the password field; then it opens with a new password, shown in mono type
with digits and symbols in their own colours. No password is made before that.

A form with several logins has one generator, which opens under the login that asked for it. As only one secret is
readable at a time, **Generate** hides a field that is shown, and **Show** on a field closes the generator.

- **Use password** puts it in the password field and says "Generated password set. Save to keep
  it."
- **Copy** copies it. The clipboard is cleared like any copied password.
- **New**, or **Generate** in the password field, makes a new one. Moving the **Length** slider
  or switching a character type (**A–Z**, **a–z**, **0–9**, **!@#**) also does.

## Options

| Option | Range | Default |
|---|---|---|
| Length | 8–128 | 20 |
| Upper case A–Z | on or off | on |
| Lower case a–z | on or off | on |
| Digits 0–9 | on or off | on |
| Symbols `!#$%&()*+,-./:;<=>?@[]^_{|}~` | on or off | on |

The defaults come from the vault's [settings](settings.md). With every type off, the panel says
"Choose at least one character type" and Use password, New and Copy are disabled.

## Limits

- There is no generator outside the item form: to get a password for another use, open
  **Add item**, choose **Generate**, **Copy**, then **Cancel**.
