# Release notes for folders and items

Text for the release that ships this feature. The version number is not chosen yet.

> **New: several credentials in one item, and folders.** Keep the password, the PIN and the recovery codes of one app
> together. Each is still revealed on its own. Sort items into folders, move many at once, and merge items you already have.
>
> **Update Sandi on all your devices first.** Sandi 0.3.0 and earlier cannot open a vault that this version has saved.
>
> **What the upgrade does.** Sandi asks before the first change to an older vault. The URL field now holds web addresses only:
> `example.com` becomes `https://example.com`, and other text is removed after Sandi has listed it. The old vault is kept,
> encrypted, beside the new one as `<name>.pre-v3-<date>-<time>.bak`. Sandi 0.3.0 opens that copy once it is renamed to
> end in `.sandi`. It does not get later changes.
>
> **Android**: a secret text on one line, such as a PIN, can now be copied. Longer texts can only be revealed.

| Format | Read | Write |
| --- | --- | --- |
| 1 and 2 | yes, always | no |
| 3 | yes | every new vault and every save |
| Later | no, and the file is left alone | no |
