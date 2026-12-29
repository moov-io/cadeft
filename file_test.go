package cadeft

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestCreateFile(t *testing.T) {
	r := require.New(t)
	type testCase struct {
		file           File
		expectedOutput string
	}
	date := time.Date(2023, 10, 2, 0, 0, 0, 0, time.UTC)
	header := NewFileHeader("0000000001", 1, &date, 12345, "CAD")
	var debitTxns []Transaction
	debitTxns = append(debitTxns,
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "12345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "12345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "12345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "12345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "12345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "12345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "12345", "Short name", "payor name", "my long name", "123456789", "1111111")))
	debitFile := NewFile(header, debitTxns)

	var creditTxns []Transaction
	creditTxns = append(creditTxns,
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "12313213", "short name", "payee name", "someone", "1231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "12313213", "short name", "payee name", "someone", "1231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "12313213", "short name", "payee name", "someone", "1231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "12313213", "short name", "payee name", "someone", "1231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "12313213", "short name", "payee name", "someone", "1231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "12313213", "short name", "payee name", "someone", "1231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "12313213", "short name", "payee name", "someone", "1231", "12345")),
	)
	creditFile := NewFile(header, creditTxns)

	var creditReturns []Transaction
	creditReturns = append(creditReturns,
		Ptr(NewCreditReturn("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReturn("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReturn("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReturn("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReturn("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReturn("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReturn("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReturn("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
	)
	creditReturnsFile := NewFile(header, creditReturns)
	var debitReturns []Transaction
	debitReturns = append(debitReturns,
		Ptr(NewDebitReturn("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReturn("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReturn("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReturn("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReturn("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReturn("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReturn("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
	)
	debitReturnsFile := NewFile(header, debitReturns)

	var creditReversals []Transaction
	creditReversals = append(creditReversals,
		Ptr(NewCreditReverse("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReverse("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReverse("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReverse("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReverse("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReverse("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
		Ptr(NewCreditReverse("900", 1000, &date, "12345", "1234567", "2222222222222222222222", "sender", "receiver", "sender full name", "54321", "7654321", "3333333333333333333333")),
	)
	creditReversalsFile := NewFile(header, creditReversals)

	var debitReversals []Transaction
	debitReversals = append(debitReversals,
		Ptr(NewDebitReverse("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReverse("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReverse("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReverse("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReverse("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReverse("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
		Ptr(NewDebitReverse("900", 1000, &date, "12345", "123", "2222222222222222222222", "someone", "payor", "some long name", "54321", "123211", "4444444444444444444444")),
	)
	debitReversalFile := NewFile(header, debitReversals)

	cases := map[string]testCase{
		"Debits only file": {
			file: debitFile,
			expectedOutput: fmt.Sprintf(`A0000000010000000001000102327512345                    CAD%s
D0000000020000000001000140000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            00000000000
D0000000030000000001000140000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
Z000000004000000000100010000000000700000000007000000000000000000000000000000000000000000000000000000000000000000%s`, strings.Repeat(" ", 1406), strings.Repeat(" ", 1352)),
		},
		"credits only file": {
			file: creditFile,
			expectedOutput: fmt.Sprintf(`A0000000010000000001000102327512345                    CAD%s
C00000000200000000010001450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000
C00000000300000000010001450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
Z000000004000000000100010000000000000000000000000000000070000000000700000000000000000000000000000000000000000000%s`, strings.Repeat(" ", 1406), strings.Repeat(" ", 1352)),
		},
		"credit returns only file": {
			file: creditReturnsFile,
			expectedOutput: fmt.Sprintf(`A0000000010000000001000102327512345                    CAD%s
I0000000020000000001000190000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  00000000000
I0000000030000000001000190000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
Z000000004000000000100010000000000000000000000000000000080000000000800000000000000000000000000000000000000000000%s`, strings.Repeat(" ", 1406), strings.Repeat(" ", 1352)),
		},
		"debit returns only file": {
			file: debitReturnsFile,
			expectedOutput: fmt.Sprintf(`A0000000010000000001000102327512345                    CAD%s
J000000002000000000100019000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  00000000000
J000000003000000000100019000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
Z000000004000000000100010000000000700000000007000000000000000000000000000000000000000000000000000000000000000000%s`, strings.Repeat(" ", 1406), strings.Repeat(" ", 1352)),
		},
		"credit reversals file": {
			file: creditReversalsFile,
			expectedOutput: fmt.Sprintf(`A0000000010000000001000102327512345                    CAD%s
E0000000020000000001000190000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  0000000000090000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  00000000000
E0000000030000000001000190000000010000232750000123451234567     2222222222222222222222000sender         receiver                      sender full name                                           0000543217654321                    3333333333333333333333  00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
Z000000004000000000100010000000000000000000000000000000000000000000000000000007000000000070000000000000000000000%s`, strings.Repeat(" ", 1406), strings.Repeat(" ", 1352)),
		},
		"debit reversals file": {
			file: debitReversalFile,
			expectedOutput: fmt.Sprintf(`A0000000010000000001000102327512345                    CAD%s
F000000002000000000100019000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  000000000009000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  00000000000
F000000003000000000100019000000001000023275000012345123         2222222222222222222222000someone        payor                         some long name                                             000054321123211                     4444444444444444444444  00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
Z000000004000000000100010000000000000000000000000000000000000000000000000000000000000000000000000000700000000007%s`, strings.Repeat(" ", 1406), strings.Repeat(" ", 1352)),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s, err := tc.file.Create()
			r.NoError(err)
			r.NoError(tc.file.Validate())
			r.Equal(tc.expectedOutput, s)
		})
	}
}

func TestReadFile(t *testing.T) {
	r := require.New(t)
	type testCase struct {
		in   string
		file File
	}
	date := time.Date(2023, 10, 2, 0, 0, 0, 0, time.UTC)
	header := NewFileHeader("0000000001", 1, &date, 12345, "CAD")
	rawDebitFile := `A0000000010000000001000102327512345                    CAD
D0000000020000000001000140000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            00000000000
D0000000030000000001000140000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
Z000000004000000000100010000000000700000000007000000000000000000000000000000000000000000000000000000000000000000`
	var debitTxns []Transaction
	debitTxns = append(debitTxns,
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "Short name", "payor name", "my long name", "123456789", "1111111")))
	debitFile := NewFile(header, debitTxns)
	debitFooter := FileFooter{
		RecordHeader: RecordHeader{
			RecordType:      FooterRecord,
			OriginatorID:    "0000000001",
			FileCreationNum: 1,
			recordCount:     4,
		},
		TotalValueOfDebit: 7000,
		TotalCountOfDebit: 7,
	}
	debitFile.Footer = &debitFooter

	require.Len(t, debitFile.GetAllDebitTxns(), 7)
	require.Empty(t, debitFile.GetAllCredits())
	require.Empty(t, debitFile.GetAllDebitReturns())
	require.Empty(t, debitFile.GetAllCreditReturns())

	rawCreditsFile := `A0000000010000000001000102327512345                    CAD
C00000000200000000010001450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000
C00000000300000000010001450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
Z000000004000000000100010000000000000000000000000000000070000000000700000000000000000000000000000000000000000000`
	var creditTxns []Transaction
	creditTxns = append(creditTxns,
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "short name", "payee name", "someone", "000001231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "short name", "payee name", "someone", "000001231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "short name", "payee name", "someone", "000001231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "short name", "payee name", "someone", "000001231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "short name", "payee name", "someone", "000001231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "short name", "payee name", "someone", "000001231", "12345")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "short name", "payee name", "someone", "000001231", "12345")),
	)
	creditFile := NewFile(header, creditTxns)
	creditFooter := FileFooter{
		RecordHeader: RecordHeader{
			RecordType:      FooterRecord,
			OriginatorID:    "0000000001",
			FileCreationNum: 1,
			recordCount:     4,
		},
		TotalValueOfCredit: 7000,
		TotalCountOfCredit: 7,
	}
	creditFile.Footer = &creditFooter

	require.Empty(t, creditFile.GetAllDebitTxns())
	require.Len(t, creditFile.GetAllCredits(), 7)
	require.Empty(t, creditFile.GetAllDebitReturns())
	require.Empty(t, creditFile.GetAllCreditReturns())

	rawCreditAndDebitFile := `A0000000010000000001000102327512345                    CAD
C00000000200000000010001450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000
C00000000300000000010001450000000100002327512345678912345       0000000000000012313213000short name     payee name                    someone                                                    00000123112345                                              00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
D0000000040000000001000140000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            0000000000040000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            00000000000
D0000000050000000001000140000000010000232759876543211234        0000000000000000012345000Short name     payor name                    my long name                                               1234567891111111                                            00000000000                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                
Z000000006000000000100010000000000700000000007000000000070000000000700000000000000000000000000000000000000000000`
	creditAndDebit := append(creditTxns, debitTxns...)
	creditsAndDebitFile := NewFile(header, creditAndDebit)
	creditsAndDebitsFooter := FileFooter{
		RecordHeader: RecordHeader{
			RecordType:      FooterRecord,
			OriginatorID:    "0000000001",
			FileCreationNum: 1,
			recordCount:     6,
		},
		TotalValueOfDebit:  7000,
		TotalCountOfDebit:  7,
		TotalValueOfCredit: 7000,
		TotalCountOfCredit: 7,
	}
	creditsAndDebitFile.Footer = &creditsAndDebitsFooter

	require.Empty(t, creditFile.GetAllDebitTxns())
	require.Len(t, creditFile.GetAllCredits(), 7)
	require.Empty(t, creditFile.GetAllDebitReturns())
	require.Empty(t, creditFile.GetAllCreditReturns())

	cases := map[string]testCase{
		"debit file": {
			in:   rawDebitFile,
			file: debitFile,
		},
		"credit file": {
			in:   rawCreditsFile,
			file: creditFile,
		},
		"credits and debits file": {
			in:   rawCreditAndDebitFile,
			file: creditsAndDebitFile,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			freader := NewReader(strings.NewReader(tc.in))
			f, err := freader.ReadFile()
			r.NoError(err)
			r.NoError(f.Validate())
			r.Equal(tc.file.Header, f.Header)
			r.Equal(tc.file.Footer, f.Footer)
			for i := 0; i < len(tc.file.Txns); i++ {
				r.Equal(tc.file.Txns[i], f.Txns[i])
			}
		})
	}
}

func newDebitFile(t *testing.T, amounts ...int64) File {
	t.Helper()
	date := time.Date(2023, 10, 2, 0, 0, 0, 0, time.UTC)
	header := NewFileHeader("0000000001", 1, &date, 12345, "CAD")
	txns := make([]Transaction, 0, len(amounts))
	for _, amount := range amounts {
		txns = append(txns, Ptr(NewDebit("400", amount, &date, "987654321", "1234", "12345", "Short name", "payor name", "my long name", "123456789", "1111111")))
	}
	return NewFile(header, txns)
}

func TestValidateRejectsMismatchedFooterTotals(t *testing.T) {
	f := newDebitFile(t, 1000, 1000)
	f.Footer = &FileFooter{
		RecordHeader: RecordHeader{
			RecordType:      FooterRecord,
			OriginatorID:    "0000000001",
			FileCreationNum: 1,
			recordCount:     3,
		},
		TotalValueOfDebit: 0,
		TotalCountOfDebit: 0,
	}
	err := f.Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "footer total value of debit: got 0 want 2000")
	require.Contains(t, err.Error(), "footer total count of debit: got 0 want 2")
}

func TestValidateAcceptsMatchingFooterTotals(t *testing.T) {
	f := newDebitFile(t, 1000, 1000)
	f.Footer = NewFileFooter(RecordHeader{
		RecordType:      FooterRecord,
		OriginatorID:    "0000000001",
		FileCreationNum: 1,
		recordCount:     3,
	}, f.Txns)
	require.NoError(t, f.Validate())
}

func TestValidateAllowsNilFooter(t *testing.T) {
	f := newDebitFile(t, 1000)
	require.Nil(t, f.Footer)
	require.NoError(t, f.Validate())
}

func TestCreateHeaderRecordCountFromJSON(t *testing.T) {
	// The record count is not in the JSON, but Logical Record Type A
	// must still be written with a count of 000000001.
	f := newDebitFile(t, 1000)
	raw, err := json.Marshal(f)
	require.NoError(t, err)

	var decoded File
	require.NoError(t, json.Unmarshal(raw, &decoded))

	out, err := decoded.Create()
	require.NoError(t, err)
	lines := strings.Split(out, "\n")
	require.Len(t, lines, 3)
	require.Equal(t, "A000000001", lines[0][:10])
	require.Equal(t, "D000000002", lines[1][:10])
	require.Equal(t, "Z000000003", lines[2][:10])
}

func TestFileJSONRoundTrip(t *testing.T) {
	date := time.Date(2023, 10, 2, 0, 0, 0, 0, time.UTC)
	header := NewFileHeader("0000000001", 1, &date, 12345, "CAD")
	txns := Transactions{
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "short name", "payee name", "someone", "000001231", "12345")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewCreditReverse("450", 1000, &date, "123456789", "12345", "0000000000000012313214", "short name", "payee name", "someone", "000001231", "12345", "0000000000000012313213")),
		Ptr(NewDebitReverse("400", 1000, &date, "987654321", "1234", "0000000000000000012346", "Short name", "payor name", "my long name", "123456789", "1111111", "0000000000000000012345")),
		Ptr(NewCreditReturn("905", 1000, &date, "000001231", "12345", "0000000000000012313215", "short name", "payee name", "someone", "123456789", "12345", "0000000000000012313213", WithStoredTransactionType("450"))),
		Ptr(NewDebitReturn("905", 1000, &date, "123456789", "1111111", "0000000000000000012347", "Short name", "payor name", "my long name", "987654321", "1234", "0000000000000000012345", WithStoredTransactionType("400"))),
	}
	f := NewFile(header, txns)
	_, err := f.Create()
	require.NoError(t, err)

	raw, err := json.Marshal(f)
	require.NoError(t, err)

	var decoded File
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.Equal(t, f.Txns, decoded.Txns)
	require.NoError(t, decoded.Validate())
}

func TestCreateFileWithFrenchNames(t *testing.T) {
	date := time.Date(2023, 10, 2, 0, 0, 0, 0, time.UTC)
	header := NewFileHeader("0000000001", 1, &date, 12345, "CAD")
	credit := Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "HYDRO-QUÉBEC", "Hélène Tremblay", "SOCIÉTÉ DE TRANSPORT DE LAVAL", "000001231", "12345"))
	debit := Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "SAQ", "François Bélanger", "SOCIÉTÉ DES ALCOOLS DU QUÉBEC", "123456789", "1111111"))
	// six credits fill a C record, the debit is alone in a D record
	f := NewFile(header, Transactions{credit, credit, credit, credit, credit, credit, debit})
	require.NoError(t, f.Validate())
	out, err := f.Create()
	require.NoError(t, err)
	for _, line := range strings.Split(out, "\n") {
		require.Equal(t, maxLineLength, utf8.RuneCountInString(line), "record %s", line[:10])
	}

	read, err := NewReader(strings.NewReader(out)).ReadFile()
	require.NoError(t, err)
	require.NoError(t, read.Validate())
	credits := read.GetAllCredits()
	require.Len(t, credits, 6)
	for _, c := range credits {
		require.Equal(t, *credit, c)
	}
	require.Equal(t, []Debit{*debit}, read.GetAllDebitTxns())

	// a value longer than its field is cut to the field's number of characters
	require.Equal(t, "SOCIÉTÉ DES ALCOOLS DU QUÉBEC ", abreviateStringToLength("SOCIÉTÉ DES ALCOOLS DU QUÉBEC INC", 30))
}

func TestValidateMissingHeader(t *testing.T) {
	var f File
	err := f.Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "file header is missing")

	// A file with transactions but no header must also return an error.
	f = newDebitFile(t, 1000)
	f.Header = nil
	err = f.Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "file header is missing")
}

func TestCreateWritesRecordTypesInFixedOrder(t *testing.T) {
	date := time.Date(2023, 10, 2, 0, 0, 0, 0, time.UTC)
	header := NewFileHeader("0000000001", 1, &date, 12345, "CAD")
	// Add the transactions in an order that is different from the output order.
	txns := Transactions{
		Ptr(NewDebitReturn("905", 1000, &date, "123456789", "1111111", "0000000000000000012347", "Short name", "payor name", "my long name", "987654321", "1234", "0000000000000000012345")),
		Ptr(NewCreditReturn("905", 1000, &date, "000001231", "12345", "0000000000000012313215", "short name", "payee name", "someone", "123456789", "12345", "0000000000000012313213")),
		Ptr(NewDebitReverse("400", 1000, &date, "987654321", "1234", "0000000000000000012346", "Short name", "payor name", "my long name", "123456789", "1111111", "0000000000000000012345")),
		Ptr(NewCreditReverse("450", 1000, &date, "123456789", "12345", "0000000000000012313214", "short name", "payee name", "someone", "000001231", "12345", "0000000000000012313213")),
		Ptr(NewCredit("450", 1000, &date, "123456789", "12345", "0000000000000012313213", "short name", "payee name", "someone", "000001231", "12345")),
		Ptr(NewDebit("400", 1000, &date, "987654321", "1234", "0000000000000000012345", "Short name", "payor name", "my long name", "123456789", "1111111")),
		Ptr(NewDebit("400", 2000, &date, "987654321", "1234", "0000000000000000012399", "Short name", "payor name", "my long name", "123456789", "1111111")),
	}
	f := NewFile(header, txns)

	var first string
	for i := 0; i < 50; i++ {
		out, err := f.Create()
		require.NoError(t, err)
		var order strings.Builder
		for _, line := range strings.Split(out, "\n") {
			if line != "" {
				order.WriteString(line[:1])
			}
		}
		if i == 0 {
			first = order.String()
			require.Equal(t, "ADCEFIJZ", first)
			continue
		}
		require.Equal(t, first, order.String(), "run %d", i)
	}

	// Transactions of the same record type keep the order of File.Txns.
	out, err := f.Create()
	require.NoError(t, err)
	read, err := NewReader(strings.NewReader(out)).ReadFile()
	require.NoError(t, err)
	debits := read.GetAllDebitTxns()
	require.Len(t, debits, 2)
	require.Equal(t, int64(1000), debits[0].GetAmount())
	require.Equal(t, int64(2000), debits[1].GetAmount())
}

func TestHeaderOnlyFileIsRejected(t *testing.T) {
	f, err := os.Open("sample_files/CO14821.txt")
	require.NoError(t, err)
	defer f.Close()
	parsed, err := NewReader(f).ReadFile()
	require.NoError(t, err)

	// A header-only file has no footer, and ReadFile rejects it.
	header, err := parsed.Header.buildHeader(1)
	require.NoError(t, err)
	_, err = NewReader(strings.NewReader(header)).ReadFile()
	require.Error(t, err)
	require.Contains(t, err.Error(), "file footer is missing")
}

func TestReadFileSkipsLinesOfBlanks(t *testing.T) {
	f, err := os.Open("sample_files/CO14821.txt")
	require.NoError(t, err)
	defer f.Close()
	raw, err := io.ReadAll(f)
	require.NoError(t, err)
	in := string(raw) + "\r\n" + strings.Repeat(" ", maxLineLength) + "\r\n"
	parsed, err := NewReader(strings.NewReader(in)).ReadFile()
	require.NoError(t, err)
	require.Len(t, parsed.Txns, 11)
}

func TestUnmarshalJSONRejectsUnknownTransactionType(t *testing.T) {
	for _, typ := range []string{"X", "c", "A", ""} {
		var txns Transactions
		err := json.Unmarshal([]byte(fmt.Sprintf(`[{"type":%q,"amount":100}]`, typ)), &txns)
		require.Error(t, err, "type %q", typ)
		require.Contains(t, err.Error(), "unrecognized transaction type")
		require.Empty(t, txns)
	}
}

func TestCreateAndValidateRejectNilTransaction(t *testing.T) {
	date := time.Now()
	txn := NewTransaction("X", "450", 100, &date, "123456789", "1234", "12345", "short", "name", "long", "123456789", "111", "222")
	require.Nil(t, txn, "NewTransaction returns nil for an unknown record type")

	f := newDebitFile(t, 1000)
	f.Txns = append(f.Txns, txn)
	require.NotPanics(t, func() {
		_, err := f.Create()
		require.Error(t, err)
		require.Contains(t, err.Error(), "transaction[1] is nil")
	})
	require.NotPanics(t, func() {
		err := f.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "transaction[1] is nil")
	})

	// The same check applies when the file has a footer.
	g := newDebitFile(t, 1000)
	_, err := g.Create()
	require.NoError(t, err)
	require.NotNil(t, g.Footer)
	g.Txns = append(g.Txns, nil)
	require.NotPanics(t, func() {
		err := g.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "transaction[1] is nil")
	})
}

func TestCreateAndValidateRejectTypedNilTransaction(t *testing.T) {
	f := newDebitFile(t, 1000)
	f.Txns = append(f.Txns, (*Debit)(nil))
	require.NotPanics(t, func() {
		_, err := f.Create()
		require.Error(t, err)
		require.Contains(t, err.Error(), "transaction[1] is nil")
	})
	require.NotPanics(t, func() {
		err := f.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "transaction[1] is nil")
	})
}

func footerTestSample(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("sample_files/CO14821.txt")
	require.NoError(t, err)
	return strings.TrimSpace(strings.ReplaceAll(string(raw), "\r\n", "\n"))
}

func TestCreateCompletesSuppliedFooter(t *testing.T) {
	sample := footerTestSample(t)
	f, err := NewReader(strings.NewReader(sample)).ReadFile()
	require.NoError(t, err)

	f.Footer = NewFileFooter(RecordHeader{}, f.Txns)
	require.NoError(t, f.Validate())
	out, err := f.Create()
	require.NoError(t, err)
	lines := strings.Split(out, "\n")
	require.True(t, strings.HasPrefix(lines[len(lines)-1], "Z"))

	again, err := NewReader(strings.NewReader(out)).ReadFile()
	require.NoError(t, err)
	require.NotNil(t, again.Footer)
	require.Len(t, again.Txns, len(f.Txns))
	require.Equal(t, FooterRecord, again.Footer.RecordType)
	require.Equal(t, f.Header.OriginatorID, again.Footer.OriginatorID)
	require.Equal(t, f.Header.FileCreationNum, again.Footer.FileCreationNum)

	// Explicit footer values are preserved.
	f.Footer.RecordType = HeaderRecord
	f.Footer.OriginatorID = "0000000999"
	f.Footer.FileCreationNum = f.Header.FileCreationNum + 1
	out, err = f.Create()
	require.NoError(t, err)
	again, err = NewReader(strings.NewReader(out)).ReadFile()
	require.NoError(t, err)
	require.Equal(t, FooterRecord, again.Footer.RecordType)
	require.Equal(t, "0000000999", again.Footer.OriginatorID)
	require.Equal(t, f.Header.FileCreationNum+1, again.Footer.FileCreationNum)
}

func TestReadFileRejectsRecordsAfterFooter(t *testing.T) {
	sample := footerTestSample(t)
	lines := strings.Split(sample, "\n")
	require.Len(t, lines, 4)

	for _, tt := range []struct {
		name  string
		extra string
	}{
		{name: "truncated second file", extra: lines[0] + "\n" + lines[1]},
		{name: "header", extra: lines[0]},
		{name: "transaction", extra: lines[1]},
		{name: "duplicate footer", extra: lines[3]},
		{name: "unknown record", extra: "X"},
		{name: "complete second file", extra: sample},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewReader(strings.NewReader(sample + "\n" + tt.extra)).ReadFile()
			require.ErrorContains(t, err, "unexpected record after the file footer")
		})
	}

	t.Run("trailing filler", func(t *testing.T) {
		crlf := strings.ReplaceAll(sample, "\n", "\r\n")
		f, err := NewReader(strings.NewReader(crlf + "\r\n\r\n    \r\n")).ReadFile()
		require.NoError(t, err)
		require.NotNil(t, f.Footer)
	})
}
