@def T
@def ModeledKeyInitList
@def ModeledColInitList
@def modeled.M
@def Register
@def TagMapping
--Init
var T#T# *t#T#

var Tags#T# = map[string]string{
	#TagMapping#
}

func init() {
	m := #modeled.M#()

	T#T# = &t#T#{
		Table: m,

		I: i#T#{
			#ModeledKeyInitList#
		},

		#ModeledColInitList#
	}

	#Register#
}

@def T
@def ModeledKeyDefList
--iTable
// i#T# includes all modeled indexes of #T#
type i#T# struct {
	#ModeledKeyDefList#
}

@def T
@def modeled.Table
@def ModeledColDefList
--tTable
// t#T# includes modeled table, indexes and column list.
type t#T# struct {
	#modeled.Table#
	I      i#T#
	schema string

	#ModeledColDefList#
}

@def T
@def builder.Model
--New
// New creates a new #T#
func (t *t#T#) New() #builder.Model# {
	return &#T#{}
}

// TagFor returns column tag mapping by name
func (t *t#T#) TagFor(name string) (string, bool) {
	v, ok := Tags#T#[name]
	return v, ok
}

@def T
@def builder.Col
@def builder.ColsOf
@def builder.Assignment
@def reflect.ValueOf
@def builder.GetColDef
@def builder.ColumnsAndValues
// AssignmentFor returns assignment by m with expects columns
func (t *t#T#) AssignmentFor(m *#T#, expects ...#builder.Col#) #builder.Assignment# {
	cs := t.Pick()
	if len(expects) > 0 {
		cs = #builder.ColsOf#(expects...)
	}
	vals := make([]any, 0, cs.Len())
	cols := make([]#builder.Col#, 0, cs.Len())
	rv := #reflect.ValueOf#(m).Elem()

	for c := range cs.Cols() {
		if !#builder.GetColDef#(c).IsAutoGen() {
			cols = append(cols, c)
			vals = append(vals, rv.FieldByName(c.FieldName()).Interface())
		}
	}

	return #builder.ColumnsAndValues#(#builder.ColsOf#(cols...), vals...)
}

@def T
@def builder.Table
--WithSchema
// WithSchema with schema for t#T#
func (t *t#T#) WithSchema(s string) #builder.Table# {
	t.schema = s
	return t
}

@def T
--Schema
// Schema returns schema of t#T#
func (t t#T#) Schema() string {
	return t.schema
}

@def T
@def TableName
--TableName
// TableName returns database table name of #T#
func (m #T#) TableName() string {
	return #TableName#
}

@def T
@def TableDesc
--TableDesc
// TableDesc returns descriptions of #T#
func (m #T#) TableDesc() []string {
	return []string{
		#TableDesc#
	}
}

@def T
@def PrimaryColList
--PrimaryKey
// PrimaryKey returns column list of #T#'s primary key
func (m #T#) PrimaryKey() []string {
	return []string{
		#PrimaryColList#
	}
}

@def T
@def IndexList
--Indexes
// Indexes returns index list of #T#
func (m #T#) Indexes() map[string][]string {
	return map[string][]string{
		#IndexList#
	}
}

@def T
@def UniqueIndexList
--UniqueIndexes
// UniqueIndexes returns unique index list of #T#
func (m #T#) UniqueIndexes() map[string][]string {
	return map[string][]string{
		#UniqueIndexList#
	}
}

@def T
@def ColumnRelList
-- ColumnRel
// ColumnRel presents soft foreign key of columns
func (m #T#) ColumnRel() map[string][]string {
	return map[string][]string{
		#ColumnRelList#
	}
}
