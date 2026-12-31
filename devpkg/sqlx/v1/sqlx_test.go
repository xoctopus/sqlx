package sqlx

import (
	"testing"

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
