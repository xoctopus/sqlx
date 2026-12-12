package types_test

import (
	"encoding/json"
	"math"
	"testing"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/pkg/types"
)

func TestID(t *testing.T) {
	t.Run("StringAndOpenAPI", func(t *testing.T) {
		Expect(t, types.ID(0).String(), Equal("0"))
		Expect(t, types.ID(9007199254740993).String(), Equal("9007199254740993"))
		Expect(t, types.ID(-42).String(), Equal("-42"))
		Expect(t, types.ID(0).OpenAPISchemaType(), Equal([]string{"string"}))
	})

	t.Run("TextMarshaling", func(t *testing.T) {
		for _, v := range []types.ID{0, 1, -1, 9007199254740993, math.MaxInt64, math.MinInt64} {
			raw, err := v.MarshalText()
			Expect(t, err, Succeed())
			Expect(t, string(raw), Equal(v.String()))

			var got types.ID
			Expect(t, got.UnmarshalText(raw), Succeed())
			Expect(t, got, Equal(v))
		}

		var got types.ID = 99
		Expect(t, got.UnmarshalText([]byte("  ")), Succeed())
		Expect(t, got, Equal(types.ID(0)))

		Expect(t, got.UnmarshalText([]byte(" 12345 ")), Succeed())
		Expect(t, got, Equal(types.ID(12345)))

		Expect(t, got.UnmarshalText([]byte("abc")), Failed())
		Expect(t, got.UnmarshalText([]byte("9223372036854775808")), Failed())
	})

	t.Run("JSONMarshaling", func(t *testing.T) {
		type payload struct {
			ID types.ID `json:"id"`
		}

		// Values above JS Number.MAX_SAFE_INTEGER (2^53 - 1) serialize as strings.
		in := payload{ID: math.MaxInt64}
		data, err := json.Marshal(in)
		Expect(t, err, Succeed())
		Expect(t, string(data), Equal(`{"id":"9223372036854775807"}`))

		var out payload
		Expect(t, json.Unmarshal(data, &out), Succeed())
		Expect(t, out, Equal(in))

		// Compatibility with raw JSON numbers, null, and empty string.
		Expect(t, json.Unmarshal([]byte(`{"id":123456}`), &out), Succeed())
		Expect(t, out.ID, Equal(types.ID(123456)))

		Expect(t, json.Unmarshal([]byte(`{"id":null}`), &out), Succeed())
		Expect(t, out.ID, Equal(types.ID(0)))

		out.ID = 7
		Expect(t, json.Unmarshal([]byte(`{"id":""}`), &out), Succeed())
		Expect(t, out.ID, Equal(types.ID(0)))

		Expect(t, json.Unmarshal([]byte(`{"id":"not-a-number"}`), &out), Failed())
		Expect(t, json.Unmarshal([]byte(`{"id":12.34}`), &out), Failed())
		Expect(t, json.Unmarshal([]byte(`{"id":"9223372036854775808"}`), &out), Failed())
	})
}
