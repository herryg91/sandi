# Sandi project defaults

Apply these defaults to new features and follow-up work, including Spec Kit
specifications, clarifications, plans, tasks, implementation and reviews.
Use them without asking for confirmation unless the user changes the scope.
Older feature checklists and validation records describe their own releases.

## Windows

Windows is a secondary target. Implement Windows changes when relevant. Use
lightweight automated checks when available and keep existing CI intact.
Defer manual Windows testing and review. Do not ask the user to provide a
device, run a walkthrough or sign off on Windows. Missing manual Windows
results do not block completion or release.

## Voice and screen readers

Focus on general use. Leave dedicated voice control, spoken feedback and
screen reader support for blind or low-vision users out of new requirements,
implementation tasks, testing, acceptance criteria and release checks.
Do not report their absence as a gap. Preserve existing support, ordinary
keyboard navigation and security checks, including tests for secret exposure.
