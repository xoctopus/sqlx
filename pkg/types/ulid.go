package types

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"github.com/oklog/ulid/v2"
)

// MakeULID returns a new random ULID.
func MakeULID() ULID {
	return ULID{ULID: ulid.Make()}
}

// ULID is a 128-bit lexicographically sortable identifier for sqlx models.
//
// Storage: embeds github.com/oklog/ulid/v2.ULID; Scan and Value use 16-byte
// binary on the wire (strings and []byte scan as Crockford text or raw bytes).
// [ULID.DBType] selects the column type per driver (postgres/duckdb uuid, sqlite
// blob, otherwise binary); [ULID.DBFixedWidth] sets width 16 for binary columns.
//
// Presentation: [ULID.MarshalJSON] and [ULID.UnmarshalJSON] use unsigned decimal
// strings; [ULID.OpenAPISchemaType] is string. Text encoding remains Crockford
// Base32 on the embedded type.
type ULID struct {
	ulid.ULID
}

func (ULID) OpenAPISchemaType() []string {
	return []string{"string"}
}

func (ULID) DBType(driver string) string {
	switch strings.ToLower(driver) {
	case "postgres", "duckdb":
		return "uuid"
	case "sqlite":
		return "blob"
	default:
		return "binary"
	}
}

func (u ULID) DBFixedWidth(driver string) *uint64 {
	if u.DBType(driver) == "binary" {
		return new(uint64(16))
	}
	return nil
}

func (u ULID) BigInt() *big.Int {
	return new(big.Int).SetBytes(u.ULID[:])
}

func (u ULID) MarshalJSON() ([]byte, error) {
	return json.Marshal(u.BigInt().String())
}

func (u *ULID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	s = strings.TrimSpace(s)
	if s == "" || s == "0" {
		*u = ULID{}
		return nil
	}
	i, ok := new(big.Int).SetString(s, 10)
	if !ok || i.Sign() < 0 || i.BitLen() > 128 {
		return fmt.Errorf("invalid ulid json: %q", s)
	}
	b := i.Bytes()
	*u = ULID{}
	copy(u.ULID[16-len(b):], b)
	return nil
}
