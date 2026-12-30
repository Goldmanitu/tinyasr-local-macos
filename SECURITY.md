# Security

This fork deliberately disables the upstream updater and model-download path at runtime. The build uses pinned TinyASR sources, verified model hashes, Go module sums, and only the required macOS permissions. No user configuration, logs, personal recordings, credentials or application tokens belong in this repository.

The focus and clipboard features are best-effort protections, not an OS-enforced network sandbox. Clipboard content may be read by other software granted access. Report problems with synthetic examples and redacted logs; never attach private speech, API keys, access tokens, passwords or personal file paths. Do not execute unknown binaries or grant permissions to unknown copies of the app.

For responsible disclosure, use GitHub's private vulnerability reporting if enabled or contact the maintainer privately through their publicly listed profile. Do not post exploit or secret details in a public issue.

Local CLI file decoding uses macOS system converters. Do not feed untrusted files, playlists or network URLs to the CLI. This source release targets macOS; retained upstream Linux code is not supported or tested in this fork.
