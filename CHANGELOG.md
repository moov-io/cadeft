## Unreleased

- Return the error "file header is missing" from `File.Validate()` when the file has no header. Before, `Validate()` stopped with a nil-pointer panic. The CLI `-validate` flag stopped with a panic on an empty file, on input that is not EFT data, and on `-mode build` with `{}`.
- Return an error from `Reader.ReadFile()` when the input has no A header record, and return the read error from the scanner. Before, the CLI `-mode parse` printed `{}` and exited with 0 for an empty file, for input that is not EFT data, and for a directory.
- Return an error from the CLI when the command line has an extra positional argument.
- Correct two typos in `file.go` and two README sentences about `Reader` and the build commands.
- Write the transaction records in a fixed order by record type (D, C, E, F, I, J) in `File.Create()`. Before, the order of the record type groups changed between runs.
- Document the record order, the LF line endings and the 1464-character padding that `File.Create()` writes.
- Document the JSON keys of the footer totals for the E and F records. The keys do not match the record types.
- **Breaking:** Return an error from `Validate()` when a C, D, E or F record has no originator's short name. Before, only the long name was required. Standard 005 requires both names in these records.
- Accept an I or J record that has only the originator's short name in `Validate()`. Standard 005 requires one of the two names in these records.

## v1.2.3 (Released 2026-12-22)

- Rename the error unwrap methods to `Unwrap`, so that `errors.Is` and `errors.As` find the cause (#137).
- Keep the segments aligned when the stream reader reads lines with trailing blanks (#136).

## v1.2.2 (Released 2026-12-17)

- Write the A record with a logical record count of `000000001` when the header was decoded from JSON (as in `-mode build`); it was written as `000000000` (#132).
- Decode `E` and `F` (reversal) transactions from JSON. They were dropped, so `-mode build` wrote a file whose Z record counted reversals that were not in it (#133).
- Pad and cut fields by character, not byte, when writing. A name with accented letters (`HYDRO-QUÉBEC`) made the segment shorter than 240 characters, and `Reader` could not read the file back (#134).

## v1.2.1 (Released 2026-12-10)

- Update the Go dependencies: golang.org/x/net (#130) and other Go modules (#131).
- Update the Go toolchain directive to v1.27.5 (#129).

## v1.2.0 (Released 2026-11-30)

- Make the CLI `-validate` flag apply in parse mode, and return an error when `-mode build` is used without `-file` (#124).
- Fix the `-validate` flag help typo ("valdidation") (#124).
- Fix the README write, stream and concurrency examples so they compile and validate (#125).
- Document installation, file fields, the CLI and the files in `sample_files/` (#125).
- Correct the credit total in `sample_files/CO14821.txt` from 72220 to 160146 so it matches the credit transactions (#125).
- Point the documentation, contributing and license links to valid URLs, and remove the Slack badge and Docker Compose testing line (#125).
- Move the CLI from `./cmd` to `./cmd/cadeft` so `go install github.com/moov-io/cadeft/cmd/cadeft@latest` installs a `cadeft` binary (#126).

See [GitHub Releases](https://github.com/moov-io/cadeft/releases) for v0.1.0 through v1.1.1.

## v0.1.0 (Released 2023-12-14)

Initial release of cadeft with parsing, writing and streaming Canadian EFT files.
