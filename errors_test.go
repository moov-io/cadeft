// Licensed to The Moov Authors under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. The Moov Authors licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package cadeft

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseErrorUnwrap(t *testing.T) {
	cause := errors.New("cause")

	t.Run("exposes the wrapped error", func(t *testing.T) {
		err := NewParseError(cause, "failed to parse")
		require.ErrorIs(t, err, cause)
		require.Equal(t, cause, errors.Unwrap(err))
		require.EqualError(t, err, "failed to parse: cause")
	})

	t.Run("exposes the wrapped error through another wrapper", func(t *testing.T) {
		err := fmt.Errorf("outer: %w", NewParseError(ErrInvalidRecordLength, ""))
		require.ErrorIs(t, err, ErrInvalidRecordLength)
	})

	t.Run("without a wrapped error", func(t *testing.T) {
		err := NewParseError(nil, "failed to parse")
		require.NoError(t, errors.Unwrap(err))
		require.NotErrorIs(t, err, cause)
	})
}

func TestValidationErrorUnwrap(t *testing.T) {
	cause := errors.New("cause")

	err := NewValidationError(cause)
	require.ErrorIs(t, err, cause)
	require.Equal(t, cause, errors.Unwrap(err))
	require.ErrorIs(t, fmt.Errorf("outer: %w", err), cause)
}

func TestTxnParseErrorsExposeCause(t *testing.T) {
	var credit Credit
	err := credit.Parse("")
	require.ErrorIs(t, err, ErrInvalidRecordLength)

	var parseErr *ParseError
	require.ErrorAs(t, err, &parseErr)

	invalidAmount := "450000000404aa231370612148211010000003036121006100001000000003000BANK OF MONTREAD1-1-OCC ZERO                 BANK OF MONTREA               00000001101140               0001012618989899                                            00000000000"
	err = credit.Parse(invalidAmount)
	var numErr *strconv.NumError
	require.ErrorAs(t, err, &numErr)
}
