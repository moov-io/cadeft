package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/moov-io/cadeft"
	"github.com/stretchr/testify/require"
)

func testCreditFile(t *testing.T, amount int64) cadeft.File {
	t.Helper()
	date := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	header := cadeft.NewFileHeader("1234567890", 1, cadeft.Ptr(date), 610, "CAD")
	txn := cadeft.NewTransaction(
		cadeft.CreditRecord,
		"450",
		amount,
		cadeft.Ptr(date),
		"123456789",
		"12345",
		"222222222222222",
		"PAYROLL CO",
		"JANE EMPLOYEE",
		"PAYROLL COMPANY INC",
		"987654321",
		"54321",
		"",
	)
	file := cadeft.NewFile(header, cadeft.Transactions{txn})
	require.NoError(t, file.Validate())
	return file
}

func writeTemp(t *testing.T, name, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))
	return path
}

func TestRunInvalidMode(t *testing.T) {
	err := run([]string{"-mode", "convert"}, strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "invalid mode")
}

func TestRunBuildRequiresFile(t *testing.T) {
	err := run([]string{"-mode", "build"}, strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "-file is required")
}

func TestRunParseValidate(t *testing.T) {
	file := testCreditFile(t, 420)
	raw, err := file.Create()
	require.NoError(t, err)
	path := writeTemp(t, "valid.eft", raw)

	var out bytes.Buffer
	require.NoError(t, run([]string{"-mode", "parse", "-validate", "-file", path}, strings.NewReader(""), &out, &bytes.Buffer{}))

	var parsed cadeft.File
	require.NoError(t, json.Unmarshal(out.Bytes(), &parsed))
	require.Len(t, parsed.Txns, 1)
	require.Equal(t, int64(420), parsed.Txns[0].GetAmount())
}

func TestRunParseValidateRejectsBadFooter(t *testing.T) {
	file := testCreditFile(t, 420)
	file.Footer = &cadeft.FileFooter{
		RecordHeader: cadeft.RecordHeader{
			RecordType:      cadeft.FooterRecord,
			OriginatorID:    "1234567890",
			FileCreationNum: 1,
		},
		TotalValueOfCredit: 1,
		TotalCountOfCredit: 1,
	}
	raw, err := file.Create()
	require.NoError(t, err)
	path := writeTemp(t, "bad-footer.eft", raw)

	var out bytes.Buffer
	err = run([]string{"-mode", "parse", "-file", path}, strings.NewReader(""), &out, &bytes.Buffer{})
	require.NoError(t, err, "parse without -validate must accept a footer that does not match the transactions")

	out.Reset()
	err = run([]string{"-mode", "parse", "-validate", "-file", path}, strings.NewReader(""), &out, &bytes.Buffer{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "footer total value of credit")
}

func TestRunBuildValidate(t *testing.T) {
	file := testCreditFile(t, 420)
	jsonPath := writeTemp(t, "file.json", mustJSON(t, file))

	var out bytes.Buffer
	require.NoError(t, run([]string{"-mode", "build", "-validate", "-file", jsonPath}, strings.NewReader(""), &out, &bytes.Buffer{}))
	require.Contains(t, out.String(), "A")
	require.Contains(t, out.String(), "C")
	require.Contains(t, out.String(), "Z")
}

func TestValidateFlagHelp(t *testing.T) {
	var stderr bytes.Buffer
	err := run([]string{"-h"}, strings.NewReader(""), &bytes.Buffer{}, &stderr)
	require.ErrorIs(t, err, flag.ErrHelp)
	require.Contains(t, stderr.String(), "apply validation to the file when building or parsing")
	require.NotContains(t, stderr.String(), "valdidation")
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

func TestGoBuildAndRunCLI(t *testing.T) {
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "cadeft")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}

	build := exec.Command("go", "build", "-o", bin, ".")
	out, err := build.CombinedOutput()
	require.NoError(t, err, "go build ./cmd/cadeft: %s", out)

	help := exec.Command(bin, "-h")
	helpOut, err := help.CombinedOutput()
	require.NoError(t, err, "cadeft -h: %s", helpOut)
	require.Contains(t, string(helpOut), "-mode")
	require.Contains(t, string(helpOut), "apply validation to the file when building or parsing")

	// parse a valid file and print JSON
	file := testCreditFile(t, 420)
	raw, err := file.Create()
	require.NoError(t, err)
	eftPath := writeTemp(t, "valid.eft", raw)
	parse := exec.Command(bin, "-mode", "parse", "-validate", "-file", eftPath)
	parseOut, err := parse.CombinedOutput()
	require.NoError(t, err, "cadeft -mode parse: %s", parseOut)
	require.Contains(t, string(parseOut), `"originator_id":"1234567890"`)

	// build mode still requires -file
	bad := exec.Command(bin, "-mode", "build")
	badOut, err := bad.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(badOut), "-file is required")
}

func TestRunParseValidateNonEFTInput(t *testing.T) {
	empty := writeTemp(t, "empty.txt", "")
	junk := writeTemp(t, "junk.txt", "hello world\n")
	jsonFile := writeTemp(t, "j.json", `{"a":1}`)
	for _, path := range []string{empty, junk, jsonFile, t.TempDir()} {
		var out bytes.Buffer
		err := run([]string{"-mode", "parse", "-validate", "-file", path}, strings.NewReader(""), &out, &bytes.Buffer{})
		require.Error(t, err, path)
		require.Empty(t, out.String(), path)

		out.Reset()
		err = run([]string{"-mode", "parse", "-file", path}, strings.NewReader(""), &out, &bytes.Buffer{})
		require.Error(t, err, path)
		require.Empty(t, out.String(), path)
	}

	// Empty standard input in parse mode must return an error.
	err := run([]string{"-mode", "parse"}, strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "file header is missing")
}

func TestRunBuildValidateEmptyJSON(t *testing.T) {
	path := writeTemp(t, "empty.json", "{}")
	var out bytes.Buffer
	err := run([]string{"-mode", "build", "-validate", "-file", path}, strings.NewReader(""), &out, &bytes.Buffer{})
	require.Error(t, err)
	require.Contains(t, err.Error(), "file header is missing")
}

func TestRunRejectsExtraArguments(t *testing.T) {
	file := testCreditFile(t, 420)
	raw, err := file.Create()
	require.NoError(t, err)
	path := writeTemp(t, "valid.eft", raw)

	var out bytes.Buffer
	err = run([]string{"-mode", "parse", "-file", path, "extra"}, strings.NewReader(""), &out, &bytes.Buffer{})
	require.Error(t, err)
	require.Contains(t, err.Error(), `unexpected argument "extra"`)
	require.Empty(t, out.String())
}

func TestRunBuildRejectsUnknownTransactionType(t *testing.T) {
	file := testCreditFile(t, 420)
	raw := mustJSON(t, file)
	for _, typ := range []string{"X", "c"} {
		bad := strings.Replace(raw, `"type":"C"`, fmt.Sprintf(`"type":%q`, typ), 1)
		require.NotEqual(t, raw, bad)
		path := writeTemp(t, "bad-"+typ+".json", bad)

		var out bytes.Buffer
		err := run([]string{"-mode", "build", "-file", path}, strings.NewReader(""), &out, &bytes.Buffer{})
		require.Error(t, err, typ)
		require.Contains(t, err.Error(), "unrecognized transaction type")
		require.Empty(t, out.String())
	}
}

func TestRunBuildValidateWithoutFooterInJSON(t *testing.T) {
	file := testCreditFile(t, 420)
	file.Footer = nil
	path := writeTemp(t, "nofooter.json", mustJSON(t, file))
	var out bytes.Buffer
	require.NoError(t, run([]string{"-mode", "build", "-validate", "-file", path}, strings.NewReader(""), &out, &bytes.Buffer{}))
	require.Contains(t, out.String(), "Z")
}

func TestRunParseRejectsUnknownRecordTypeAndHeaderOnlyFile(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "sample_files", "CO14821.txt"))
	require.NoError(t, err)
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	require.Equal(t, "C", lines[1][:1])

	unknown := append([]string(nil), lines...)
	unknown[1] = "X" + unknown[1][1:]
	headerOnly := lines[0] + "\n"

	for name, contents := range map[string]string{
		"unknown record type": strings.Join(unknown, "\n"),
		"header only":         headerOnly,
	} {
		path := writeTemp(t, "case.eft", contents)
		for _, args := range [][]string{
			{"-mode", "parse", "-file", path},
			{"-mode", "parse", "-validate", "-file", path},
		} {
			var out bytes.Buffer
			err := run(args, strings.NewReader(""), &out, &bytes.Buffer{})
			require.Error(t, err, "%s %v", name, args)
			require.Empty(t, out.String(), name)
		}
	}
}
