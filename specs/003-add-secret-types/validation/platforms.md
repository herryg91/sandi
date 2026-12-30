# Platform findings

**Date** 2026-12-30 · **Task** T004 · **Device** disposable Android 15 (API 35) arm64 emulator

## Android clipboard feasibility: gate failed

Measured with the probe and the observer in `tests/android/clipboard/` (target SDK 35, no
permission, sensitive clip, random owner marker, timer plus inexact alarm). The observer is a
separate foreground app. Neither app logs clipboard content.

| Scenario | Deadline | Observed | Result |
| --- | --- | --- | --- |
| Sandi stays in front | 10 s | Content readable, verified and cleared 0.1 s after the deadline | pass |
| Switch to another app, clip unchanged | 10 s | Timer ran on time. Description and content were both denied. The clip stayed until the return, 16.5 s late | **fail** |
| Switch to another app, clip unchanged | 30 s | Timer on time, alarm 22.5 s late, both denied. The clip stayed until the return, 31.7 s late | **fail** |
| Another app copies another value | 10 s | Replacement survived. On return the marker did not match | pass |
| Another app copies an identical value | 10 s | Replacement survived. Content matched, the marker did not | pass |

An app that is not in front cannot read the clipboard or its description since Android 10, so it
cannot tell its own clip from a replacement. It can clear on time without looking, or protect a
replacement, but not both. The checks for a background lock and for quit fail for the same reason.

**Consequence** Copy of a Secret Text stays off on Android (T038, T040, T043). Release of that path
stays blocked. Copy of a Login password keeps its released behavior, a clear without a check,
described in [clipboard](../../../docs/howitwork/clipboard.md#android). Desktop is not affected.

**Not tested** Every other Android version and any physical phone.

## Pinned Fyne v2.8.4

| Area | Finding |
| --- | --- |
| Multiline input | `widget/entry.go` returns the default keyboard for a multiline field before it looks at `Password`, so a masked multiline field gets a normal keyboard on Android |
| Android input type | `GoNativeActivity` sets no-suggestions flags but never `IME_FLAG_NO_PERSONALIZED_LEARNING` |
| Copy and cut | `widget.Entry` skips copy and cut only while `Password` is true, so Show would allow both |
| File picker | `GoNativeActivity` asks for a persistable grant on a folder pick |
| Accessibility | Present behind the build tag `accessibility`, off by default |
| Relink | `scripts/apk-relink.sh` compiles project Java with javac and merges it with d8 |

## Assistive tools

VoiceOver is part of the macOS host. TalkBack is installed on the emulator image
(`com.google.android.marvin.talkback`) but has not been run yet. Narrator and Orca need machines
that are not available. The compatibility record states what was run.
