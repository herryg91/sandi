# Security policy

Sandi holds people's passwords, so security reports are the most important feedback this
project gets. Thank you for taking the time.

## Reporting a vulnerability

**Please do not open a public issue, pull request or discussion for a security problem.**

Report it privately through GitHub's private vulnerability reporting:
[Report a vulnerability](https://github.com/herryg91/sandi/security/advisories/new)
(the **Security** tab of the repository, then **Report a vulnerability**). Only the maintainers
can see the report.

Please include:

- the version or commit you tested, and the operating system;
- what an attacker needs (for example: a copy of the vault file, write access to its folder,
  code running as the same user, physical access);
- what they get, and the steps or a proof of concept to reproduce it;
- any fix or mitigation you suggest.

Never send a real vault or a real password. Make a test vault with a throwaway master password.

## What happens next

Sandi is maintained by a small volunteer team, so these are goals rather than guarantees:

| Step | Aim |
|---|---|
| We acknowledge your report | within 7 days |
| We confirm or rule out the problem and tell you our assessment | within 14 days |
| We keep you updated | at least every 14 days until it is fixed |
| We release a fix | within 90 days for confirmed problems, sooner for severe ones |
| We publish an advisory | when the fix is released, crediting you unless you prefer not to be named |

Please give us that time before you disclose the problem publicly. If we stop responding, you
may disclose after 90 days from your report.

## Supported versions

Only the latest release gets security fixes. Sandi is pre-release (0.x); please upgrade before
reporting, and check whether the problem is already fixed on the `main` branch.

## Scope

**In scope**: anything that breaks a protection Sandi claims, for example:

- reading anything from a vault file without the master password, or making guesses cheaper;
- changing a vault file without Sandi noticing;
- losing or corrupting a vault through a save, a crash or a sync conflict;
- secrets left in logs, error messages, preferences, temporary files, the clipboard after it
  should be cleared, or the app's memory after lock;
- any network connection made by the app;
- weak or biased generated passwords;
- a vulnerable or license-incompatible dependency.

The [threat model](docs/threat-model.md) lists each protection and its test.

**Out of scope**, unless you find a way around the stated limit: the situations the
[threat model](docs/threat-model.md#not-covered) and README list as not covered, such as malware
with administrator or root rights, keyloggers, a rooted phone, rollback to an older genuine copy
of the vault, physical attacks on memory, and a forgotten or reused master password.

## Safe harbour

We will not take legal action against anyone who researches Sandi in good faith, follows this
policy, uses only their own test vaults and devices, and gives us reasonable time to fix a
problem before disclosing it. There is no bug bounty.
