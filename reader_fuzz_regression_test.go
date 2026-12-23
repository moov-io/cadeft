package cadeft

import (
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
	for _, in := range []string{"", "\n", "hello world", `{"a":1}`, "   "} {
		_, err := NewReader(strings.NewReader(in)).ReadFile()
		require.Error(t, err, "input %q", in)
		require.Contains(t, err.Error(), "file header is missing", "input %q", in)
	}
}

func TestReadFileReturnsScannerError(t *testing.T) {
	// A line longer than the 1 MiB scanner buffer makes the scanner fail.
	in := "A" + strings.Repeat("X", 2*1024*1024) + "\n"
	_, err := NewReader(strings.NewReader(in)).ReadFile()
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to read file")
}
