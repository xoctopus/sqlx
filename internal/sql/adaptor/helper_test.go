package adaptor

import (
	"testing"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/internal/def"
	"github.com/xoctopus/sqlx/pkg/builder"
)

func TestNormalizeDefault(t *testing.T) {
	u64 := func(v uint64) *uint64 { return &v }
	str := func(v string) *string { return &v }

	cases := []struct {
		name     string
		def      builder.ColumnDef
		wantVal  string
		wantOmit bool
	}{
		// Nil / nullable NULL
		{name: "NilDefault", def: builder.ColumnDef{DataType: "INT"}, wantOmit: true},
		{name: "NullableDefaultNull", def: builder.ColumnDef{DataType: "VARCHAR", Null: true, Default: str("NULL")}, wantOmit: true},
		{name: "NullableDefaultNullLower", def: builder.ColumnDef{DataType: "VARCHAR", Null: true, Default: str(" null ")}, wantOmit: true},
		{name: "NonNullDefaultNullKept", def: builder.ColumnDef{DataType: "VARCHAR", Null: false, Default: str("NULL")}, wantVal: "'NULL'"},
		{name: "CatalogNullableWordNull", def: builder.ColumnDef{DataType: "VARCHAR", Null: true, Default: str("null"), DefineFrom: def.DefineFromCatalog}, wantVal: "'null'"},

		// DECIMAL / NUMERIC
		{name: "DecimalZeroScale4", def: builder.ColumnDef{DataType: "DECIMAL", Precision: u64(4), Default: str("0")}, wantVal: "0.0000"},
		{name: "DecimalZeroDotZeroScale4", def: builder.ColumnDef{DataType: "DECIMAL", Precision: u64(4), Default: str("0.0")}, wantVal: "0.0000"},
		{name: "DecimalZeroScale4Exact", def: builder.ColumnDef{DataType: "DECIMAL", Precision: u64(4), Default: str("0.0000")}, wantVal: "0.0000"},
		{name: "DecimalNegZeroScale4", def: builder.ColumnDef{DataType: "DECIMAL", Precision: u64(4), Default: str("-0.0")}, wantVal: "0.0000"},
		{name: "DecimalOnePointTwoScale4", def: builder.ColumnDef{DataType: "DECIMAL", Precision: u64(4), Default: str("1.2")}, wantVal: "1.2000"},
		{name: "DecimalOnePointTwoExact", def: builder.ColumnDef{DataType: "DECIMAL", Precision: u64(4), Default: str("1.2000")}, wantVal: "1.2000"},
		{name: "DecimalNegScale4", def: builder.ColumnDef{DataType: "DECIMAL", Precision: u64(4), Default: str("-1.5")}, wantVal: "-1.5000"},
		{name: "DecimalQuotedZeroScale2", def: builder.ColumnDef{DataType: "DECIMAL", Precision: u64(2), Default: str("'0'")}, wantVal: "0.00"},
		{name: "DecimalScale0", def: builder.ColumnDef{DataType: "DECIMAL", Default: str("0.0")}, wantVal: "0"},
		{name: "NumericScale2", def: builder.ColumnDef{DataType: "NUMERIC", Precision: u64(2), Default: str("3")}, wantVal: "3.00"},
		{name: "DecimalUnparseable", def: builder.ColumnDef{DataType: "DECIMAL", Precision: u64(2), Default: str("(1+1)")}, wantVal: "(1+1)"},

		// FLOAT / DOUBLE
		{name: "FloatZero", def: builder.ColumnDef{DataType: "FLOAT", Default: str("0")}, wantVal: "0"},
		{name: "FloatZeroDotZero", def: builder.ColumnDef{DataType: "FLOAT", Default: str("0.0")}, wantVal: "0"},
		{name: "FloatNegZero", def: builder.ColumnDef{DataType: "FLOAT", Default: str("-0.0")}, wantVal: "0"},
		{name: "FloatTrailingZero", def: builder.ColumnDef{DataType: "FLOAT", Default: str("1.20")}, wantVal: "1.2"},
		{name: "FloatNeg", def: builder.ColumnDef{DataType: "FLOAT", Default: str("-0.5")}, wantVal: "-0.5"},
		{name: "FloatSci", def: builder.ColumnDef{DataType: "FLOAT", Default: str("1e3")}, wantVal: "1000"},
		{name: "FloatBigSci", def: builder.ColumnDef{DataType: "FLOAT", Default: str("1e10")}, wantVal: "10000000000"},
		{name: "DoubleZeroDotZero", def: builder.ColumnDef{DataType: "DOUBLE", Default: str("0.0")}, wantVal: "0"},
		{name: "DoubleSciSmall", def: builder.ColumnDef{DataType: "DOUBLE", Default: str("1e-3")}, wantVal: "0.001"},
		{name: "DoubleSciTiny", def: builder.ColumnDef{DataType: "DOUBLE", Default: str("1e-7")}, wantVal: "0.0000001"},
		{name: "DoublePrecisionQuoted", def: builder.ColumnDef{DataType: "DOUBLE PRECISION", Default: str("'1.5'")}, wantVal: "1.5"},
		{name: "FloatUnparseable", def: builder.ColumnDef{DataType: "FLOAT", Default: str("(RAND())")}, wantVal: "(RAND())"},

		// Integer bases
		{name: "IntZero", def: builder.ColumnDef{DataType: "INT", Default: str("0")}, wantVal: "0"},
		{name: "IntQuotedZero", def: builder.ColumnDef{DataType: "INT", Default: str("'0'")}, wantVal: "0"},
		{name: "IntPlusFive", def: builder.ColumnDef{DataType: "INT", Default: str("+5")}, wantVal: "5"},
		{name: "IntNegOne", def: builder.ColumnDef{DataType: "BIGINT", Default: str("-1")}, wantVal: "-1"},
		{name: "BigintMaxUint64", def: builder.ColumnDef{DataType: "BIGINT", Default: str("18446744073709551615")}, wantVal: "18446744073709551615"},
		{name: "TinyintFalse", def: builder.ColumnDef{DataType: "TINYINT", Default: str("FALSE")}, wantVal: "0"},
		{name: "TinyintTrue", def: builder.ColumnDef{DataType: "TINYINT", Default: str("true")}, wantVal: "1"},
		{name: "MediumintQuoted", def: builder.ColumnDef{DataType: "MEDIUMINT", Default: str("'42'")}, wantVal: "42"},

		// BIT
		{name: "BitZero", def: builder.ColumnDef{DataType: "BIT", Default: str("0")}, wantVal: "b'0'"},
		{name: "BitOne", def: builder.ColumnDef{DataType: "BIT", Default: str("1")}, wantVal: "b'1'"},
		{name: "BitQuotedZero", def: builder.ColumnDef{DataType: "BIT", Default: str("'0'")}, wantVal: "b'0'"},
		{name: "BitLiteralZero", def: builder.ColumnDef{DataType: "BIT", Default: str("b'0'")}, wantVal: "b'0'"},
		{name: "BitLiteralLeadingZeros", def: builder.ColumnDef{DataType: "BIT", Default: str("B'00101'")}, wantVal: "b'101'"},

		// Temporal
		{name: "DateLiteral", def: builder.ColumnDef{DataType: "DATE", Default: str("'2000-01-01'")}, wantVal: "'2000-01-01'"},
		{name: "DateCatalog", def: builder.ColumnDef{DataType: "DATE", Default: str("2000-01-01"), DefineFrom: def.DefineFromCatalog}, wantVal: "'2000-01-01'"},
		{name: "TimePrecision3Pad", def: builder.ColumnDef{DataType: "TIME", Precision: u64(3), Default: str("'00:00:00'")}, wantVal: "'00:00:00.000'"},
		{name: "DatetimePrecision3Pad", def: builder.ColumnDef{DataType: "DATETIME", Precision: u64(3), Default: str("'0001-01-01 00:00:00'")}, wantVal: "'0001-01-01 00:00:00.000'"},
		{name: "DatetimePrecision6Pad", def: builder.ColumnDef{DataType: "DATETIME", Precision: u64(6), Default: str("'0001-01-01 00:00:00'")}, wantVal: "'0001-01-01 00:00:00.000000'"},
		{name: "DatetimePrecision3Trim", def: builder.ColumnDef{DataType: "DATETIME", Precision: u64(3), Default: str("'0001-01-01 00:00:00.123456'")}, wantVal: "'0001-01-01 00:00:00.123'"},
		{name: "DatetimePrecision0Trim", def: builder.ColumnDef{DataType: "DATETIME", Default: str("'0001-01-01 00:00:00.000'")}, wantVal: "'0001-01-01 00:00:00'"},
		{name: "DatetimeCatalog", def: builder.ColumnDef{DataType: "DATETIME", Precision: u64(3), Default: str("0001-01-01 00:00:00.000"), DefineFrom: def.DefineFromCatalog}, wantVal: "'0001-01-01 00:00:00.000'"},
		{name: "TimestampCurrent", def: builder.ColumnDef{DataType: "TIMESTAMP", Default: str("CURRENT_TIMESTAMP")}, wantVal: "CURRENT_TIMESTAMP"},
		{name: "DatetimeCurrentPrec3", def: builder.ColumnDef{DataType: "DATETIME", Precision: u64(3), Default: str("CURRENT_TIMESTAMP(3)")}, wantVal: "CURRENT_TIMESTAMP(3)"},
		{name: "DatetimeNow", def: builder.ColumnDef{DataType: "DATETIME", Default: str("now()")}, wantVal: "now()"},

		// String / binary
		{name: "VarcharEmptyQuoted", def: builder.ColumnDef{DataType: "VARCHAR", Default: str("''")}, wantVal: "''"},
		{name: "VarcharEscapedQuoted", def: builder.ColumnDef{DataType: "VARCHAR", Default: str("'a''b'")}, wantVal: "'a''b'"},
		{name: "VarcharUnquotedQuote", def: builder.ColumnDef{DataType: "VARCHAR", Default: str("a'b")}, wantVal: "'a''b'"},
		{name: "VarcharSpacePreserved", def: builder.ColumnDef{DataType: "VARCHAR", Default: str("' '")}, wantVal: "' '"},
		{name: "VarcharSpaceCatalog", def: builder.ColumnDef{DataType: "VARCHAR", Default: str(" "), DefineFrom: def.DefineFromCatalog}, wantVal: "' '"},
		{name: "VarcharWordNullCode", def: builder.ColumnDef{DataType: "VARCHAR", Default: str("'null'")}, wantVal: "'null'"},
		{name: "VarcharWordNullCatalog", def: builder.ColumnDef{DataType: "VARCHAR", Default: str("null"), DefineFrom: def.DefineFromCatalog}, wantVal: "'null'"},
		{name: "VarcharWordTrueCatalog", def: builder.ColumnDef{DataType: "VARCHAR", Default: str("true"), DefineFrom: def.DefineFromCatalog}, wantVal: "'true'"},
		{name: "VarcharWordNowCatalog", def: builder.ColumnDef{DataType: "VARCHAR", Default: str("now"), DefineFrom: def.DefineFromCatalog}, wantVal: "'now'"},
		{name: "TextExprDefault", def: builder.ColumnDef{DataType: "TEXT", Default: str("('')")}, wantVal: "('')"},

		// Unknown type passthrough
		{name: "OtherType", def: builder.ColumnDef{DataType: "CUSTOM", Default: str("foo")}, wantVal: "foo"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, omit := NormalizeDefault(tc.def)
			Expect(t, omit, Equal(tc.wantOmit))
			Expect(t, got, Equal(tc.wantVal))
		})
	}
}
