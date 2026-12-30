package internal_test

import (
	"context"
	"slices"
	"testing"

	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/sqlx/example/models"
	"github.com/xoctopus/sqlx/hack"
	"github.com/xoctopus/sqlx/pkg/builder"
	"github.com/xoctopus/sqlx/pkg/frag"
	"github.com/xoctopus/sqlx/pkg/migrator/internal"
)

func TestGenerateDocuments(t *testing.T) {
	a := hack.NewAdaptor(t, "mysql://root@localhost:13306/test_sql_meta?multiStatements=true&interpolateParams=true")

	fragments := slices.Concat(
		internal.GenerateTableDocuments(t.Context(), a, models.Catalog),
		internal.GenerateTableColumnDocuments(t.Context(), a, models.Catalog),
		internal.GenerateTableEnumerationDocument(t.Context(), a, models.Catalog),
	)

	err := a.Tx(t.Context(), func(ctx context.Context) error {
		for _, f := range fragments {
			if _, err := a.Exec(ctx, f); err != nil {
				return err
			}
		}
		return nil
	})
	Expect(t, err, Succeed())
}

func TestGenerateDocuments_NoEnumAndEmptyCatalog(t *testing.T) {
	id := builder.C("f_id", builder.WithColFieldName("ID"), builder.WithColDefOf(int64(0), ",autoincr"))
	noEnumTab := builder.T("t_no_enum", id, builder.PK(builder.ColsOf(id)))
	noEnumCat := builder.NewCatalog()
	noEnumCat.Add(noEnumTab)

	dsns := []struct {
		name string
		dsn  string
	}{
		{"MySQL", "mysql://root@localhost:13306/test_sql_meta?multiStatements=true&interpolateParams=true"},
		{"TiDB", "tidb://root@localhost:14000/test_sql_meta?multiStatements=true&interpolateParams=true"},
	}

	for _, tc := range dsns {
		t.Run(tc.name, func(t *testing.T) {
			a := hack.NewAdaptor(t, tc.dsn)

			t.Run("NoEnum", func(t *testing.T) {
				enumFrags := internal.GenerateTableEnumerationDocument(t.Context(), a, noEnumCat)
				q, _ := frag.Collect(t.Context(), frag.Compose("\n", enumFrags...))
				Expect(t, q, Not(ContainsSubString("INSERT INTO sql_meta_enumeration")))

				fragments := slices.Concat(
					internal.GenerateTableDocuments(t.Context(), a, noEnumCat),
					internal.GenerateTableColumnDocuments(t.Context(), a, noEnumCat),
					enumFrags,
				)
				err := a.Tx(t.Context(), func(ctx context.Context) error {
					for _, f := range fragments {
						if _, err := a.Exec(ctx, f); err != nil {
							return err
						}
					}
					return nil
				})
				Expect(t, err, Succeed())
			})

			t.Run("EmptyCatalog", func(t *testing.T) {
				empty := builder.NewCatalog()
				fragments := slices.Concat(
					internal.GenerateTableDocuments(t.Context(), a, empty),
					internal.GenerateTableColumnDocuments(t.Context(), a, empty),
					internal.GenerateTableEnumerationDocument(t.Context(), a, empty),
				)
				q, _ := frag.Collect(t.Context(), frag.Compose("\n", fragments...))
				Expect(t, q, Not(ContainsSubString("INSERT INTO")))

				err := a.Tx(t.Context(), func(ctx context.Context) error {
					for _, f := range fragments {
						if _, err := a.Exec(ctx, f); err != nil {
							return err
						}
					}
					return nil
				})
				Expect(t, err, Succeed())
			})
		})
	}
}
