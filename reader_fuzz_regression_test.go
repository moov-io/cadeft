package cadeft

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadFile_ShortTxnLineNoPanic(t *testing.T) {
	inputs := []string{"", "C", "D", "A", "Z", "Cshort"}
	for _, in := range inputs {
		require.NotPanics(t, func() {
			r := NewReader(strings.NewReader(in))
			_, _ = r.ReadFile()
		}, "input %q", in)
	}
}

func TestReadFileRequiresHeader(t *testing.T) {
	for _, in := range []string{"", "\n", "   "} {
		_, err := NewReader(strings.NewReader(in)).ReadFile()
		require.Error(t, err, "input %q", in)
		require.Contains(t, err.Error(), "file header is missing", "input %q", in)
	}
	// Input that is not EFT data starts with an unknown record type.
	for _, in := range []string{"hello world", `{"a":1}`} {
		_, err := NewReader(strings.NewReader(in)).ReadFile()
		require.Error(t, err, "input %q", in)
		require.Contains(t, err.Error(), "unrecognized record type", "input %q", in)
	}
}

func TestReadFileReturnsScannerError(t *testing.T) {
	// A line longer than the 1 MiB scanner buffer makes the scanner fail.
	in := "A" + strings.Repeat("X", 2*1024*1024) + "\n"
	_, err := NewReader(strings.NewReader(in)).ReadFile()
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to read file")
}

func TestReadFileRejectsUnknownRecordTypeAndMissingFooter(t *testing.T) {
	f, err := os.Open("sample_files/CO14821.txt")
	require.NoError(t, err)
	defer f.Close()
	raw, err := io.ReadAll(f)
	require.NoError(t, err)
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	require.Equal(t, "C", lines[1][:1])
	require.Equal(t, "Z", lines[3][:1])

	join := func(ls []string) string { return strings.Join(ls, "\n") }
	replace := func(i int, c string) string {
		ls := append([]string(nil), lines...)
		ls[i] = c + ls[i][1:]
		return join(ls)
	}

	file, err := NewReader(strings.NewReader(join(lines))).ReadFile()
	require.NoError(t, err)
	require.Len(t, file.Txns, 11)

	for _, c := range []string{"X", "c", "S", "Y"} {
		_, err := NewReader(strings.NewReader(replace(1, c))).ReadFile()
		require.Error(t, err, "record type %q", c)
		require.Contains(t, err.Error(), "unrecognized record type: "+c)
	}

	// Corrupt footer record type.
	_, err = NewReader(strings.NewReader(replace(3, "Y"))).ReadFile()
	require.Error(t, err)
	require.Contains(t, err.Error(), "unrecognized record type: Y")

	// Missing footer.
	_, err = NewReader(strings.NewReader(join(lines[:3]))).ReadFile()
	require.Error(t, err)
	require.Contains(t, err.Error(), "file footer is missing")

	// Header only.
	_, err = NewReader(strings.NewReader(lines[0])).ReadFile()
	require.Error(t, err)
	require.Contains(t, err.Error(), "file footer is missing")
}
