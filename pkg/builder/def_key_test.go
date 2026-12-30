package builder_test

import (
	"testing"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/internal/def"
	"github.com/xoctopus/sqlx/pkg/builder"
	"github.com/xoctopus/sqlx/pkg/frag"
)

func TestKeys(t *testing.T) {
	tab := builder.T("t_demo")
	var (
		cID        = builder.C("f_id", builder.WithColFieldName("ID"))
		cName      = builder.C("f_name", builder.WithColFieldName("Name"))
		cOrg       = builder.C("f_org", builder.WithColFieldName("Org"))
		cDeletedAt = builder.C("f_deleted_at", builder.WithColFieldName("DeletedAt"))
	)

	tab.(builder.ColsManager).AddCol(cID, cName, cOrg, cDeletedAt)
	tab.(builder.KeysManager).AddKey(
		builder.PK(builder.ColsOf(cID)),
		builder.UK(
			"ui_name",
			builder.ColsOf(tab.C("f_name")),
			builder.WithKeyMethod("BTREE"),
			builder.WithKeyColumnOptions(def.ResolveKeyColumnOptions("Name,NULLS,FIRST")),
		),
		builder.K(
			"i_org",
			builder.ColsOf(tab.C("f_org"), tab.C("DeletedAt")),
		),
	)

	t.Run("KeyColumnsDef", func(t *testing.T) {
		Expect(t, builder.KeyColumnsDefOf(tab.K("primary")), BeFragment("f_id"))
		Expect(t, builder.KeyColumnsDefOf(tab.K("ui_name")), BeFragment("f_name NULLS FIRST"))
		Expect(t, builder.KeyColumnsDefOf(tab.K("i_org")), BeFragment("f_org,f_deleted_at"))
	})

	t.Run("K", func(t *testing.T) {
		Expect(t, tab.K("PRIMARY").Name(), Equal("primary"))
		Expect(t, tab.K("NON"), BeNil[builder.Key]())
		Expect(t, tab.K("PRIMARY").IsPrimary(), BeTrue())
		Expect(t, tab.K("ui_name").IsUnique(), BeTrue())
		Expect(t, tab.K("ui_name").(builder.KeyDef).Method(), Equal("BTREE"))
		Expect(
			t,
			tab.K("ui_name").(builder.KeyDef).ColumnOptions(),
			Equal([]builder.KeyColumnOption{{Name: "Name", Options: []string{"NULLS", "FIRST"}}}),
		)
		Expect(t, tab.K("ui_name").IsNil(), BeFalse())
		Expect(t, tab.K("ui_name").String(), Equal("t_demo_ui_name"))
		Expect(t, frag.Func(tab.K("ui_name").Frag), BeFragment(tab.K("ui_name").Name()))
	})

	t.Run("GetKeyTable", func(t *testing.T) {
		k := builder.K("k", builder.ColsOf(builder.C("a").Of(tab))).Of(tab)
		Expect(t, builder.GetKeyTable(k), Equal(tab))

		k = builder.Key(nil)
		Expect(t, builder.GetKeyTable(k), Equal[builder.Table](nil))
	})

	t.Run("ColsOrder", func(t *testing.T) {
		tabOrder := builder.T(
			"t_order",
			cID, cName, cOrg, cDeletedAt,
			builder.PK(builder.ColsOf(cOrg, cID)),
			builder.K("i_rev", builder.ColsOf(tab.C("DeletedAt"), tab.C("f_org"))),
		)
		Expect[Fragment](t, builder.ColsIterOf(tabOrder.K("i_rev").Cols()), BeFragment("f_deleted_at,f_org"))
		Expect[Fragment](t, builder.ColsIterOf(tabOrder.K("primary").Cols()), BeFragment("f_org,f_id"))
	})
}
