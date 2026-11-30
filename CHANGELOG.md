## Unreleased

- Make the CLI `-validate` flag apply in parse mode, and return an error when `-mode build` is used without `-file`.
- Fix the `-validate` flag help typo ("valdidation").
- Fix the README write, stream and concurrency examples so they compile and validate.
- Document installation, file fields, the CLI and the files in `sample_files/`.
- Correct the credit total in `sample_files/CO14821.txt` from 72220 to 160146 so it matches the credit transactions.
- Point the documentation, contributing and license links to valid URLs, and remove the Slack badge and Docker Compose testing line.
- Move the CLI from `./cmd` to `./cmd/cadeft` so `go install github.com/moov-io/cadeft/cmd/cadeft@latest` installs a `cadeft` binary.

See [GitHub Releases](https://github.com/moov-io/cadeft/releases) for v0.1.0 through v1.1.1.

## v0.1.0 (Released 2023-12-14)

Initial release of cadeft with parsing, writing and streaming Canadian EFT files.
