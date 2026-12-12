package def_test

import (
	"reflect"
	"testing"

	"github.com/xoctopus/typx/pkg/typx"
	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/internal/def"
)

func TestParseColDef(t *testing.T) {
	typ := typx.NewRType(reflect.TypeFor[int]())
	var cases = []struct {
		name string
		def  *def.ColumnDef
		tag  reflect.StructTag
	}{
		{
			name: "AutoInc",
			def:  &def.ColumnDef{AutoInc: true},
			tag:  reflect.StructTag(`db:",autoincr"`),
		},
		{
			name: "AutoRandom",
			def:  &def.ColumnDef{AutoRandom: true},
			tag:  reflect.StructTag(`db:",autorand"`),
		},
		{
			name: "Null",
			def:  &def.ColumnDef{Null: true},
			tag:  reflect.StructTag(`db:",null"`),
		},
		{
			name: "Width",
			def:  &def.ColumnDef{Width: new(uint64(10))},
			tag:  reflect.StructTag(`db:",width=10"`),
		},
		{
			name: "Precision",
			def:  &def.ColumnDef{Precision: new(uint64(10))},
			tag:  reflect.StructTag(`db:",precision=10"`),
		},
		{
			name: "Default",
			def:  &def.ColumnDef{Default: new("'abc def'")},
			tag:  reflect.StructTag(`db:",default='abc def'"`),
		},
		{
			name: "DefaultEmpty",
			def:  &def.ColumnDef{Default: new("''")},
			tag:  reflect.StructTag(`db:",default=''"`),
		},
		{
			name: "OnUpdate",
			def:  &def.ColumnDef{OnUpdate: new("CURRENT_TIMESTAMP(3)")},
			tag:  reflect.StructTag(`db:",onupdate=CURRENT_TIMESTAMP(3)"`),
		},
		{
			name: "Deprecated",
			def:  &def.ColumnDef{Deprecated: &def.DeprecatedActions{RenameTo: "f_new_column_name"}},
			tag:  reflect.StructTag(`db:",deprecated=f_new_column_name"`),
		},
		{
			name: "NoFlag",
			def:  &def.ColumnDef{},
			tag:  reflect.StructTag(`json:"abc"`),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.def.Tag = c.tag
			got := def.ParseColDef(typ, c.tag)
			Expect(t, typ.String(), Equal(got.Type.String()))
			got.Type = nil
			Expect(t, got, Equal(c.def))
		})
	}

	t.Run("AutoIncAndAutoRandomConflict", func(t *testing.T) {
		ExpectPanic[error](t, func() {
			def.ParseColDef(typ, reflect.StructTag(`db:",autoincr,autorand"`))
		})
	})
}
