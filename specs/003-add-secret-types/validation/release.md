# Release notes for typed entries

**Task** T078 · Text for the release that ships this feature. The version number is not chosen yet.

> **New: secret texts and secret files.** Beside logins, a vault now holds texts of up to 64 KB, such as
> recovery codes, and files of up to 256 KB, such as a key file.
>
> **Which vaults open where**
>
> | Your vault | Sandi 0.2.3 and earlier | This version |
> |---|---|---|
> | Made by 0.2.3 or earlier, logins only | reads and writes | reads and writes, and keeps it that way |
> | The same vault after its first secret text or file | does not open it: "needs a newer version" | reads and writes |
> | A new vault | does not open it | reads and writes |
>
> Update Sandi on **all** your devices before you make a new vault or add the first text or file. Sandi asks
> before it upgrades a vault and keeps the old one beside it as `<name>.pre-v2-<time>.bak`. Earlier versions
> can open that copy, but it does not get later changes.
>
> **A downloaded file is not protected.** Anyone who can open the folder can read it.
>
> **Android**: a secret text cannot be copied yet. Reveal it instead.

| Format | Read | Write |
| --- | --- | --- |
| Version 1 | yes, always | only a vault that is version 1 already, and only logins |
| Version 2 | yes | every new vault, and a version 1 vault after the user agrees |
| Later versions | no, and the file is left alone | no |
