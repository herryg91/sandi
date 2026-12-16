# How does OnePass lock and unlock your passwords? {#onepass-encryption}

Your vault file is locked with a key made from your master password. While the vault is open, each password sits in its own **sealed envelope**, and only the one you ask for is opened, for a moment.

- On disk, everything is locked: titles, sites, usernames, passwords and notes. A stolen file shows nothing.[](source:plan)
- The key is made by a deliberately slow machine, so guessing your master password takes years, not hours.[](source:argon2)
- Any change to the file, even one bit, breaks its seal, and OnePass refuses to open it.[](source:aead)
- While the vault is open, passwords stay sealed in memory. Locking destroys the temporary key, so the envelopes become useless.

@answer scope="OnePass 001 design (plan.md, research R4–R6) · not built yet · sample data is fake"
@meta locale=en
@source plan title="OnePass 001 plan: research R4, R5, R6 and contracts/vault-format.md" url=https://github.com/herryg91/onepass/blob/main/specs/001-vault-basics/research.md
@source argon2 title="RFC 9106: Argon2 memory-hard function" url=https://www.rfc-editor.org/rfc/rfc9106
@source aead title="RFC 8439: ChaCha20 and Poly1305" url=https://www.rfc-editor.org/rfc/rfc8439
@source xchacha title="XChaCha20-Poly1305 (draft-irtf-cfrg-xchacha)" url=https://datatracker.ietf.org/doc/html/draft-irtf-cfrg-xchacha-03

## What goes into the lock? {#ingredients}

| Ingredient | In everyday terms | Where it lives |
| --- | --- | --- |
| Master password | The one secret you remember | Only in your head. Never written to disk {good:Never stored} |
| Salt | A random pinch added to your password, new on every save | In the file's front page. Not secret |
| Nonce | A one-time serial number for each lock, new on every save | In the file's front page. Not secret |
| File key | The key that locks the whole file, cut from your password and the salt | Nowhere. Cut again each time, then wiped |
| Temporary key | A random key that seals each password while the vault is open | Only in memory. Destroyed on lock |

@callout level=note title="Why is the front page not secret?"
The front page (the "header") holds the recipe: salt, nonce and machine settings. OnePass needs it to cut the key again.
Knowing the recipe does not help an attacker. They still need your master password.

## What happens when OnePass saves the file? {#save}

@workflow id=save-flow title="Saving: locking the whole file"
| role external | What you give |
| role backend | Your data |
| role security | Key or lock step |
| role database | The file on disk |
| master | Master password | external |
| salt | New random salt | backend |
| kdf | Slow key machine | security |
| filekey | File key | security |
| entries | All your entries | backend |
| lock | Lock and seal | security |
| file | pwd.onepass | database |
| master > kdf | |
| salt > kdf | |
| kdf > filekey | 0.3 s |
| filekey > lock | |
| entries > lock | |
| lock > file | locked | emphasis |

@steps id=save-steps
| s-kdf | Slow key machine | Your password and a fresh salt go through `Argon2id`. It needs 64 MiB of memory and about 0.3 s on a laptop. That is nothing for you, but enormous for someone trying billions of guesses. | save-flow | kdf |
| s-lock | Lock and seal | `XChaCha20` scrambles all entries with the file key. `Poly1305` then adds a 16-byte seal that covers the scrambled data and the front page. | save-flow | lock |
| s-file | pwd.onepass | The file is the front page (80 bytes) plus the sealed data. The file key is wiped from memory. The previous file is kept as `pwd.onepass.bak`. | save-flow | file |

## What happens when you unlock? {#unlock}

@workflow id=unlock-flow title="Unlocking: checking the seal first"
| role external | What you give or see |
| role backend | Your data |
| role security | Key or check step |
| role database | The file on disk |
| file | pwd.onepass | database |
| recipe | Read the front page | backend |
| typed | Password you type | external |
| kdf | Slow key machine | security |
| check | Seal matches? | security |
| open | Entries unlocked | backend |
| refuse | Same error message | external |
| file > recipe | |
| recipe > kdf | salt |
| typed > kdf | |
| kdf > check | file key |
| check > open | yes | emphasis |
| check > refuse | no | security |

@steps id=unlock-steps
| u-recipe | Read the front page | OnePass checks that this is a OnePass file and that the settings are sane. Nothing secret is opened yet. | unlock-flow | recipe |
| u-kdf | Slow key machine | Your typed password and the salt from the front page cut a key. The right password cuts the same key as on save. | unlock-flow | kdf |
| u-check | Seal matches? | A wrong password cuts a wrong key, and the seal does not match. A changed file breaks the seal too. | unlock-flow | check |
| u-refuse | Same error message | Both cases show "Wrong master password or damaged vault file". An attacker cannot tell which one happened. | unlock-flow | refuse |

@callout level=note title="There is no stored password to compare"
OnePass never stores your password or a hash of it. The seal is the only check, so there is nothing else in the file to attack.

## What stays in memory while the vault is open? {#memory}

@workflow id=reseal-flow title="Right after unlock: one envelope per secret"
| role backend | Readable data |
| role security | Sealed or key |
| open | Entries unlocked | backend |
| skey | Temporary key | security |
| names | Titles, sites, usernames | backend |
| envelopes | Passwords and notes | security |
| wipe | Unlocked copy wiped | backend |
| open > names | stay readable |
| open > envelopes | sealed one by one | emphasis |
| skey > envelopes | |
| envelopes > wipe | then | dashed |

@steps id=reseal-steps
| r-skey | Temporary key | OnePass makes a random 32-byte key in memory. It is not made from your password and is never saved. | reseal-flow | skey |
| r-env | Passwords and notes | Each password and each note is sealed in its own envelope with the temporary key. Your master password is sealed too, because the next save needs it. | reseal-flow | envelopes |
| r-names | Titles, sites, usernames | These stay readable, so the list and the search box work as you type. | reseal-flow | names |
| r-wipe | Unlocked copy wiped | The fully unlocked copy and the file key are overwritten with zeros, a few milliseconds after unlock. | reseal-flow | wipe |

## What happens when you reveal or copy one password? {#reveal}

@workflow id=reveal-flow title="Reveal or copy: one envelope at a time"
| role external | You |
| role security | Sealed or key |
| role backend | Readable for a moment |
| tap | You tap Reveal | external |
| env | GitHub envelope | security |
| skey | Temporary key | security |
| plain | Shown or copied | backend |
| zero | Wiped right after | backend |
| lockbtn | You lock | external |
| tap > skey | asks |
| skey > env | opens one |
| env > plain | | emphasis |
| plain > zero | |
| lockbtn > skey | destroys | security |

@steps id=reveal-steps
| v-env | GitHub envelope | Only this envelope is opened. The Bank password and every other one stay sealed. | reveal-flow | env |
| v-plain | Shown or copied | The password appears on screen, or goes to the clipboard, which clears itself after 30 s. | reveal-flow | plain |
| v-zero | Wiped right after | The opened bytes are overwritten with zeros as soon as they are on screen or on the clipboard. | reveal-flow | zero |
| v-lock | You lock | Locking destroys the temporary key. Every envelope left in memory becomes random noise. Auto-lock does the same after 5 minutes idle. | reveal-flow | lockbtn |

## Why two keys? {#two-keys}

| | File key | Temporary key |
| --- | --- | --- |
| Made from | Your password, by the slow machine | Random, instantly |
| Protects against | Someone who steals the **file** (a leaked Drive, a lost USB stick) | Someone who reads the **memory** (crash reports, swap files) |
| Lives for | A moment, then wiped | While the vault is open |

## Who can see what? {#who-sees-what}

| Someone who has… | What they get |
| --- | --- |
| Your vault file only | Nothing readable. They must guess your master password, slowly {good:Protected} |
| Your vault file, changed by them | OnePass refuses to open it {good:Detected} |
| A memory dump while the vault is open | The list of your accounts, but not the passwords {caution:Account names leak} |
| Full control of your unlocked computer | Everything. They can read the temporary key or record your typing {bad:Not protected} |

@callout level=warning title="What no password manager can stop"
If malware already controls your computer, it can watch you type the master password. OnePass's threat model says so plainly.
Keep your computer updated, and lock the vault when you step away.
