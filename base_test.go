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
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestOriginatorNames(t *testing.T) {
	const (
		short = "CANADIANCO"
		long  = "CANADIAN COMPUTER COMPANY"
	)
	// Standard 005, Section D, Appendix 2, data elements 11 and 13: both names are compulsory,
	// except in I and J records, which must contain one of them.
	cases := []struct {
		name        string
		short, long string
		valid       map[RecordType]bool
	}{
		{"both names", short, long, map[RecordType]bool{
			CreditRecord: true, DebitRecord: true, CreditReverseRecord: true, DebitReverseRecord: true, ReturnCreditRecord: true, ReturnDebitRecord: true,
		}},
		{"short name only", short, "", map[RecordType]bool{ReturnCreditRecord: true, ReturnDebitRecord: true}},
		{"long name only", "", long, map[RecordType]bool{ReturnCreditRecord: true, ReturnDebitRecord: true}},
		{"no name", "", "", nil},
	}
	recordTypes := []RecordType{CreditRecord, DebitRecord, CreditReverseRecord, DebitReverseRecord, ReturnCreditRecord, ReturnDebitRecord}

	date := time.Date(2024, time.January, 15, 0, 0, 0, 0, time.UTC)
	for _, tc := range cases {
		for _, recordType := range recordTypes {
			t.Run(tc.name+"/"+string(recordType), func(t *testing.T) {
				txn := NewTransaction(recordType, "450", 30000, &date, "061400152", "4004777777", "0032004201545211176012",
					tc.short, "Tim Jones", tc.long, "000410202", "01111122222", "0032002201545211176012")

				// The result is the same after the record is written and read back.
				header := NewFileHeader("0000000610", 1, &date, 610, "CAD")
				file := NewFile(header, Transactions{txn})
				contents, err := file.Create()
				require.NoError(t, err)
				read, err := NewReader(strings.NewReader(contents)).ReadFile()
				require.NoError(t, err)
				require.Len(t, read.Txns, 1)

				for _, err := range []error{txn.Validate(), read.Validate()} {
					if tc.valid[recordType] {
						require.NoError(t, err)
						continue
					}
					missing := "OriginatorShortName"
					if tc.short != "" {
						missing = "OriginatorLongName"
					}
					require.ErrorContains(t, err, missing)
				}
			})
		}
	}
}
