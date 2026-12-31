package types

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ID is a signed 64-bit surrogate identifier for sqlx models.
//
// Design and trade-offs:
//
//  1. Signed int64 instead of uint64:
//     - SQL identity/surrogate integer types are signed in the SQL standard
//     and major dialects (BIGINT / PostgreSQL BIGSERIAL / TiDB AUTO_RANDOM).
//     - Go's database/sql treats integer driver.Value as int64 and
//     sql.Result.LastInsertId returns int64. Passing a uint64 with the high
//     bit set (value >= 1<<63) fails with
//     "uint64 values with high bit set are not supported". Using int64 keeps
//     insert args, scan targets, and LastInsertId in one representation.
//
//  2. String representation in JSON and OpenAPI:
//     - JavaScript Number is IEEE-754 double precision with a max safe integer
//     of 2^53 - 1 (9007199254740991). 64-bit IDs—especially distributed or
//     random IDs with high shard bits (such as TiDB AUTO_RANDOM)—routinely
//     exceed this limit and lose precision on the frontend.
//     - [ID.MarshalJSON] always encodes as a base-10 JSON string and
//     [ID.OpenAPISchemaType] reports "string". [ID.UnmarshalJSON] accepts
//     both quoted strings and raw JSON numbers (with null or "" as 0) for
//     compatibility with existing callers.
//
// ref:
//   - https://pkg.go.dev/database/sql/driver#Value
//   - https://www.postgresql.org/docs/current/datatype-numeric.html
//   - https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Number/MAX_SAFE_INTEGER
type ID int64

// String returns the base-10 string representation of id.
func (id ID) String() string {
	return strconv.FormatInt(int64(id), 10)
}

// OpenAPISchemaType declares ID as a JSON string to prevent frontend precision loss.
func (ID) OpenAPISchemaType() []string {
	return []string{"string"}
}

// MarshalText encodes id as base-10 UTF-8 text.
func (id ID) MarshalText() ([]byte, error) {
	return strconv.AppendInt(nil, int64(id), 10), nil
}

// UnmarshalText parses a base-10 int64 from text; empty text decodes to 0.
func (id *ID) UnmarshalText(text []byte) error {
	s := strings.TrimSpace(string(text))
	if s == "" {
		*id = 0
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid id %q: %w", s, err)
	}
	*id = ID(v)
	return nil
}

// MarshalJSON encodes id as a base-10 JSON string.
func (id ID) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, 22)
	b = append(b, '"')
	b = strconv.AppendInt(b, int64(id), 10)
	b = append(b, '"')
	return b, nil
}

// UnmarshalJSON decodes id from either a JSON string or a JSON integer.
// null and empty string decode to 0.
func (id *ID) UnmarshalJSON(data []byte) error {
	b := bytes.TrimSpace(data)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		*id = 0
		return nil
	}
	if b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		return id.UnmarshalText([]byte(s))
	}
	return id.UnmarshalText(b)
}

// Serial is a monotonically increasing database-generated primary key embed (column f_id).
//
// Design and trade-offs:
//
//   - Dialect-agnostic logical intent: each adaptor translates `autoincr` to its
//     native ordered auto-increment mechanism (MySQL/TiDB/Doris AUTO_INCREMENT,
//     PostgreSQL BIGSERIAL/IDENTITY, SQLite AUTOINCREMENT).
//   - Preserves monotonic ordering, which is convenient for single-node
//     databases and ordered scans, but can create write hotspots on the trailing
//     range/region in range-partitioned distributed databases. For hotspot-free
//     distributed inserts, prefer [Random].
//   - Best-effort backfill: generated `Create` populates this field only when
//     `sql.Result.LastInsertId()` succeeds with `id > 0`. Backfill is not
//     guaranteed across drivers (e.g., PostgreSQL/`pgx` does not support
//     `LastInsertId()`), so business logic should not rely on database-generated
//     surrogate keys.
type Serial struct {
	// ID 自增主键
	ID ID `db:"f_id,autoincr" json:"-"`
}

// Random is an unordered, hotspot-avoiding database-generated primary key embed (column f_id).
//
// Design and trade-offs:
//
//   - Dialect-agnostic logical intent: expresses a database-generated, globally
//     unique 64-bit integer primary key that explicitly gives up monotonic
//     ordering so distributed databases can spread writes evenly across
//     regions/ranges/splits (e.g., TiDB AUTO_RANDOM, CockroachDB unique_rowid /
//     unordered_unique_rowid, Cloud Spanner bit-reversed positive sequences).
//   - Single-node or hash-bucketed adaptors (MySQL, PostgreSQL, SQLite, Doris)
//     have no range-tail write hotspot and degrade `autorand` to their native
//     auto-increment attribute.
//   - Trade-off: keeps a compact 8-byte BIGINT primary key without application-side
//     ID generation, but values are NOT ordered by insertion time. Do not rely on
//     `ORDER BY f_id` for recency; use a creation timestamp column or [ULID].
//   - Best-effort backfill: generated `Create` populates this field only when
//     `sql.Result.LastInsertId()` succeeds with `id > 0`. Backfill is not
//     guaranteed across drivers (e.g., PostgreSQL/`pgx` does not support
//     `LastInsertId()`), so business logic should not rely on database-generated
//     surrogate keys.
//
// ref:
//   - https://docs.pingcap.com/tidb/stable/auto-random/
//   - https://www.cockroachlabs.com/docs/stable/functions-and-operators#id-generation-functions
//   - https://cloud.google.com/spanner/docs/primary-key-default-value#bit-reversed-positive-sequence
type Random struct {
	// ID 随机主键
	ID ID `db:"f_id,autorand" json:"-"`
}
