## Unreleased

- Return the error "file header is missing" from `File.Validate()` when the file has no header. Before, `Validate()` stopped with a nil-pointer panic. The CLI `-validate` flag stopped with a panic on an empty file, on input that is not EFT data, and on `-mode build` with `{}`.
- Return an error from `Reader.ReadFile()` when the input has no A header record, and return the read error from the scanner. Before, the CLI `-mode parse` printed `{}` and exited with 0 for an empty file, for input that is not EFT data, and for a directory.
- Return an error from the CLI when the command line has an extra positional argument.
- Correct two typos in `file.go` and two README sentences about `Reader` and the build commands.
- **Breaking:** Return an error from `Reader.ReadFile()` when a line starts with a record type that is not `A`, `C`, `D`, `E`, `F`, `I`, `J` or `Z`. Before, `ReadFile()` skipped the line, so it dropped transactions without an error.
- **Breaking:** Return an error from `Reader.ReadFile()` when the file has no Z footer record. Before, `ReadFile()` returned the file without a footer and without an error.
- **Breaking:** Return the error "file footer is missing" from `File.Validate()` when the file has no footer. Before, `Validate()` did not check a missing footer, so a file with only a header passed validation. `File.Create()` writes the footer when `File.Footer` is nil, so call `Validate()` after `Create()` for a file that you build. The CLI `-mode build -validate` now validates after `Create()`, so JSON without `file_footer` still passes.
- **Breaking:** Return an error from `Transactions.UnmarshalJSON()` when a transaction `type` is not `C`, `D`, `E`, `F`, `I` or `J`. Before, the decoder dropped the transaction, so `-mode build` wrote a file without it.
- Return an error from `File.Create()` and `File.Validate()` when a transaction is nil. Before, both stopped with a nil-pointer panic. `NewTransaction()` returns nil for a record type that is not a transaction record type.

- Make the CLI `-validate` flag apply in parse mode, and return an error when `-mode build` is used without `-file`.
- Fix the `-validate` flag help typo ("valdidation").
- Fix the README write, stream and concurrency examples so they compile and validate.
- Document installation, file fields, the CLI and the files in `sample_files/`.
- Correct the credit total in `sample_files/CO14821.txt` from 72220 to 160146 so it matches the credit transactions.
- Point the documentation, contributing and license links to valid URLs, and remove the Slack badge and Docker Compose testing line.
- Move the CLI from `./cmd` to `./cmd/cadeft` so `go install github.com/moov-io/cadeft/cmd/cadeft@latest` installs a `cadeft` binary.
- Write the A record with a logical record count of `000000001` when the header was decoded from JSON (as in `-mode build`); it was written as `000000000`.
- Decode `E` and `F` (reversal) transactions from JSON. They were dropped, so `-mode build` wrote a file whose Z record counted reversals that were not in it.
- Pad and cut fields by character, not byte, when writing. A name with accented letters (`HYDRO-QUÉBEC`) made the segment shorter than 240 characters, and `Reader` could not read the file back.

See [GitHub Releases](https://github.com/moov-io/cadeft/releases) for v0.1.0 through v1.1.1.

## v0.1.0 (Released 2023-12-14)

Initial release of cadeft with parsing, writing and streaming Canadian EFT files.
