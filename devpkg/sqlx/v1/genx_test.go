package sqlx_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	_ "github.com/xoctopus/genx/devpkg/docx"
	_ "github.com/xoctopus/genx/devpkg/enumx"
	"github.com/xoctopus/genx/pkg/genx"
	"github.com/xoctopus/x/misc/must"
	. "github.com/xoctopus/x/testx"

	_ "github.com/xoctopus/sqlx/devpkg/sqlx/v1"
	"github.com/xoctopus/sqlx/example/models"
)

func Example() {
	root := filepath.Join(must.NoErrorV(os.Getwd()), "..", "..", "..")

	ctx := genx.NewContext(&genx.Args{
		Entrypoint: []string{
			filepath.Join(root, "testdata"),
			filepath.Join(root, "testdata", "v2"),
			filepath.Join(root, "example", "models"),
		},
	})

	if err := ctx.Execute(context.Background(), genx.Get()...); err != nil {
		panic(err)
	}

	// Output:
}

func TestCRUDGenerationSwitch(t *testing.T) {
	userT := reflect.TypeFor[*models.User]()
	for _, method := range []string{"Create", "List", "Count", "FetchByID"} {
		_, ok := userT.MethodByName(method)
		Expect(t, ok, BeTrue())
	}

	snapshotT := reflect.TypeFor[*models.OrderSnapshot]()
	for _, method := range []string{"Create", "List", "Count", "FetchByID"} {
		_, ok := snapshotT.MethodByName(method)
		Expect(t, ok, BeFalse())
	}
}
