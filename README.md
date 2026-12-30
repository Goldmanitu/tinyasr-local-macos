# TinyASR Local for macOS

**Offline voice typing, where you type.** A privacy-focused, unofficial macOS fork of TinyASR Desktop, built on Telegram's open TinyASR speech engine. Hold a keyboard shortcut, speak, release, and insert a transcript into the focused text field, or paste it with Command-V.

[Русский](README.ru.md) · [Attribution and licenses](NOTICE.md) · [Security notes](SECURITY.md)

## Features

- Apple Silicon macOS 13+; English, Russian and Ukrainian in a compact pinned language pack.
- Default shortcut: **left Command + left Option**. Change it in the menu bar (two or three distinct keys, at least one modifier and at most one ordinary key). Choose an unused shortcut: the OS's own shortcuts are not suppressed.
- A menu bar status item marked **ASR**, audio cues and a live waveform centered above the bottom of the current display.
- Final text is saved to the local clipboard; press Command-V if automatic insertion is unavailable. The app does not read the previous clipboard contents.
- Automatic insertion checks the original focused text element and process before each Unicode chunk; if focus moves, the transcript remains available for manual paste. Control characters become spaces in automatic insertion; the clipboard preserves the full text.
- No account, telemetry integration, automatic updater or on-demand language downloads in this fork. Microphone and Accessibility permissions are required for dictation.

## Build and run

This is a source release; the local ad-hoc signature is not Apple notarization. Build on a Mac with Apple Silicon. Install Xcode Command Line Tools, Go 1.27.5 or later, and Rust with Cargo from their official sources. The build downloads the two pinned model files and Go dependencies; both use published digests/checksums. It builds the Rust/C engine and Go desktop app from the included source. No remote install scripts are run.

```bash
./scripts/build-macos.sh
```

Open `build/TinyASR Local.app` in Finder. Grant Microphone and Accessibility to **this application only** if you trust the build. No Gatekeeper changes are required or recommended. Start in an empty TextEdit document and try the default shortcut. To stop the app, quit from the menu bar.

Run local file transcription without the menu bar:

```bash
./build/TinyASR\ Local.app/Contents/MacOS/TinyASR\ Local transcribe example.wav --lang ru --json
```

## Privacy and limitations

Speech recognition is local. The interface uses macOS keyboard-event and Accessibility APIs to detect the shortcut and target the text field; this is a sensitive permission. It does not collect typed text. Clipboard backup is marked confidential and current-host-only using the MyGo macOS pasteboard implementation; third-party clipboard managers may still read it. The previous clipboard value is intentionally replaced.

The target check is best effort, not atomic. A focus race within one application can still cause partial insertion; keep the cursor in the intended field and use manual paste if needed. Secure text fields are rejected when identified. Unavailable Accessibility elements fall back to clipboard. No text is automatically submitted. The recording is capped at two minutes; wait for recognition to finish before starting another recording. Applications that do not accept synthetic Unicode events can use the clipboard.

Testing: deterministic offline-policy, shortcut, Unicode/focus guard and overlay geometry tests; native CLI recognition tested on Apple Silicon. The menu bar, hotkey, microphone and insertion need interactive macOS confirmation on each build. This software is provided as-is; it has no independent security certification.

## Credits and license

GPL-3.0. Forked from [TinyASR Desktop by rmay1er](https://github.com/rmay1er/tinyasr-desktop); speech engine from [TinyASR by dkaraush](https://github.com/dkaraush/tinyasr). The original licenses and notices are retained. This is not an official Telegram, Handy or Apple product. See [NOTICE](NOTICE.md) for precise revisions and [THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES).
