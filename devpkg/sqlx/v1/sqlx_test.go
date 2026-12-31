package sqlx

import (
	"go/types"
	"testing"

	s "github.com/xoctopus/genx/pkg/snippet"
	"github.com/xoctopus/typx/pkg/typx"
	. "github.com/xoctopus/x/testx"
)

func TestParseDirectiveOptions(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		cases := []struct {
			param string
			want  bool
		}{
			{"", false},
			{"   ", false},
			{"crud", true},
			{"CRUD", true},
			{" crud ", true},
		}
		for _, tc := range cases {
			Expect(t, parseDirectiveOptions("Demo", tc.param), Equal(tc.want))
		}
	})

	t.Run("InvalidPanics", func(t *testing.T) {
		for _, param := range []string{"curd", "nocrud", "crud,unknown", "crud,", ",crud"} {
			t.Run(param, func(t *testing.T) {
				var recovered any
				func() {
					defer func() { recovered = recover() }()
					parseDirectiveOptions("Demo", param)
				}()
				Expect(t, recovered, NotBeNil[any]())
			})
		}
	})
}

func TestModel_DeletionMarker(t *testing.T) {
	pkg := types.NewPackage("example.com/demo", "demo")
	emptySig := types.NewSignatureType(nil, nil, nil, nil, nil, false)
	delIface := types.NewInterfaceType([]*types.Func{
		types.NewFunc(0, pkg, "MarkDeletedAt", emptySig),
	}, nil).Complete()
	modIface := types.NewInterfaceType([]*types.Func{
		types.NewFunc(0, pkg, "MarkModifiedAt", emptySig),
	}, nil).Complete()

	makeModel := func(name, method string) *Model {
		obj := types.NewTypeName(0, pkg, name, nil)
		named := types.NewNamed(obj, types.NewStruct(nil, nil), nil)
		recv := types.NewVar(0, pkg, "m", types.NewPointer(named))
		named.AddMethod(types.NewFunc(0, pkg, method, types.NewSignatureType(recv, nil, nil, nil, nil, false)))
		return &Model{
			typ:                 typx.NewTType(named),
			ptr:                 typx.NewTType(types.NewPointer(named)),
			tDeletionMarker:     delIface,
			tModificationMarker: modIface,
		}
	}

	delModel := makeModel("DelOnly", "MarkDeletedAt")
	Expect(t, delModel.DeletionMarker(), NotBeNil[s.Snippet]())

	modModel := makeModel("ModOnly", "MarkModifiedAt")
	Expect(t, modModel.DeletionMarker(), BeNil[s.Snippet]())
}
