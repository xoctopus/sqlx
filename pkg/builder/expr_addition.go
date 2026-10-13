package builder

import (
	"cmp"
	"context"
	"slices"

	"github.com/xoctopus/sqlx/pkg/frag"
)

// Addition is a SQL clause attached to a statement (WHERE, JOIN, ...).
type Addition interface {
	frag.Fragment

	Type() AdditionType
}

// AdditionType identifies the kind of an Addition.
type AdditionType int8

const (
	Addition_JOIN AdditionType = iota + 1
	Addition_WHERE
	Addition_GROUP_BY
	Addition_ORDER_BY
	Addition_ON_CONFLICT
	Addition_ON_DUPLICATE
	Addition_LIMIT
	Addition_RETURNING
	Addition_FOR_UPDATE
	Addition_FOR_SHARE
	Addition_COMBINATION
	Addition_COMMENT = 127
)

// Additions is an ordered collection of Addition clauses.
type Additions []Addition

func (as Additions) IsNil() bool {
	return len(as) == 0
}

func (as Additions) Frag(ctx context.Context) frag.Iter {
	return func(yield func(string, []any) bool) {
		additions := slices.SortedFunc(slices.Values(as), func(a, b Addition) int {
			return cmp.Compare(a.Type(), b.Type())
		})

		for _, a := range additions {
			if HasToggle(ctx, TOGGLE__SKIP_COMMENTS) && a.Type() == Addition_COMMENT ||
				HasToggle(ctx, TOGGLE__SKIP_JOIN) && a.Type() == Addition_JOIN {
				continue
			}

			if frag.IsNil(a) {
				continue
			}

			if a.Type() != Addition_COMMENT {
				if !yield(" ", nil) {
					return
				}
			}

			for q, args := range a.Frag(ctx) {
				yield(q, args)
			}
		}
	}
}

// AsAddition wraps f as an Addition of type t.
func AsAddition(t AdditionType, f frag.Fragment) Addition {
	return &addition{Fragment: f, T: t}
}

// ExtractAdditions returns additions matching type t.
func ExtractAdditions(t AdditionType, additions ...Addition) (filtered Additions) {
	for _, a := range additions {
		if frag.IsNil(a) {
			continue
		}
		if a.Type() == t {
			filtered = append(filtered, a)
		}
	}
	return
}

type addition struct {
	frag.Fragment

	T AdditionType
}

func (a *addition) Type() AdditionType {
	return a.T
}

func (a *addition) IsNil() bool {
	return a == nil || frag.IsNil(a.Fragment)
}
