package adaptor

import (
	"math"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/xoctopus/sqlx/internal/def"
	"github.com/xoctopus/sqlx/pkg/builder"
)

var temporalDefaultKeywords = []string{
	"CURRENT_TIMESTAMP",
	"NOW",
	"LOCALTIME",
	"LOCALTIMESTAMP",
	"UTC_TIMESTAMP",
}

// NormalizeDefault returns the canonical SQL DEFAULT expression for dd.
// When omit is true, callers should omit the DEFAULT clause entirely.
func NormalizeDefault(dd builder.ColumnDef) (val string, omit bool) {
	if dd.Default == nil {
		return "", true
	}

	raw := *dd.Default
	trimmed := strings.TrimSpace(raw)
	if dd.Null && dd.DefineFrom != def.DefineFromCatalog && strings.EqualFold(trimmed, "NULL") {
		return "", true
	}

	dt := strings.ToUpper(strings.TrimSpace(dd.DataType))
	switch dt {
	case "DECIMAL", "NUMERIC":
		s := unquoteSingle(trimmed)
		d, err := decimal.NewFromString(s)
		if err != nil {
			return raw, false
		}
		if d.IsZero() {
			d = decimal.Zero
		}
		scale := int32(0)
		if dd.Precision != nil {
			scale = int32(*dd.Precision)
		}
		return d.StringFixed(scale), false

	case "FLOAT", "DOUBLE", "DOUBLE PRECISION":
		s := unquoteSingle(trimmed)
		bitSize := 64
		if dt == "FLOAT" {
			bitSize = 32
		}
		v, err := strconv.ParseFloat(s, bitSize)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return raw, false
		}
		if v == 0 {
			v = 0
		}
		return strconv.FormatFloat(v, 'f', -1, bitSize), false

	case "TINYINT", "SMALLINT", "MEDIUMINT", "INT", "INTEGER", "BIGINT":
		s := unquoteSingle(trimmed)
		if strings.EqualFold(s, "TRUE") {
			return "1", false
		}
		if strings.EqualFold(s, "FALSE") {
			return "0", false
		}
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return strconv.FormatInt(i, 10), false
		}
		if u, err := strconv.ParseUint(s, 10, 64); err == nil {
			return strconv.FormatUint(u, 10), false
		}
		return raw, false

	case "BIT":
		if len(trimmed) >= 3 && (trimmed[0] == 'b' || trimmed[0] == 'B') && trimmed[1] == '\'' && trimmed[len(trimmed)-1] == '\'' {
			if u, err := strconv.ParseUint(trimmed[2:len(trimmed)-1], 2, 64); err == nil {
				return "b'" + strconv.FormatUint(u, 2) + "'", false
			}
			return raw, false
		}
		if u, err := strconv.ParseUint(unquoteSingle(trimmed), 10, 64); err == nil {
			return "b'" + strconv.FormatUint(u, 2) + "'", false
		}
		return raw, false

	case "DATE", "TIME", "DATETIME", "TIMESTAMP":
		if isTemporalKeyword(trimmed) || isWrappedExpr(trimmed) {
			return trimmed, false
		}
		lit := unquoteSingle(trimmed)
		if dd.DefineFrom == def.DefineFromCatalog {
			lit = raw
		}
		if dt != "DATE" {
			lit = normalizeFractionalSeconds(lit, dd.Precision)
		}
		return quoteSingle(lit), false

	case "CHAR", "VARCHAR", "TINYTEXT", "TEXT", "MEDIUMTEXT", "LONGTEXT",
		"BINARY", "VARBINARY", "TINYBLOB", "BLOB", "MEDIUMBLOB", "LONGBLOB":
		if dd.DefineFrom == def.DefineFromCatalog {
			return quoteSingle(raw), false
		}
		if isWrappedExpr(trimmed) {
			return trimmed, false
		}
		if isSingleQuoted(raw) {
			return raw, false
		}
		return quoteSingle(raw), false

	default:
		return raw, false
	}
}

func isSingleQuoted(s string) bool {
	return len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\''
}

func unquoteSingle(s string) string {
	if isSingleQuoted(s) {
		return strings.TrimSpace(strings.ReplaceAll(s[1:len(s)-1], "''", "'"))
	}
	return s
}

func quoteSingle(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func isWrappedExpr(s string) bool {
	return strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")")
}

func isTemporalKeyword(s string) bool {
	up := strings.ToUpper(s)
	for _, k := range temporalDefaultKeywords {
		if strings.HasPrefix(up, k) {
			return true
		}
	}
	return false
}

func normalizeFractionalSeconds(lit string, precision *uint64) string {
	if !strings.Contains(lit, ":") {
		return lit
	}
	base, frac, hasDot := lit, "", false
	if idx := strings.LastIndexByte(lit, '.'); idx >= 0 {
		candidate := lit[idx+1:]
		allDigits := true
		for i := 0; i < len(candidate); i++ {
			if candidate[i] < '0' || candidate[i] > '9' {
				allDigits = false
				break
			}
		}
		if allDigits {
			base, frac, hasDot = lit[:idx], candidate, true
		}
	}
	p := 0
	if precision != nil {
		p = int(*precision)
	}
	if p == 0 {
		if hasDot {
			return base
		}
		return lit
	}
	if len(frac) < p {
		frac += strings.Repeat("0", p-len(frac))
	} else if len(frac) > p {
		frac = frac[:p]
	}
	return base + "." + frac
}
