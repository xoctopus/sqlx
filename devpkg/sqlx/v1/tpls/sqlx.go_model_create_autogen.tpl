@def T
@def context.Context
@def helper.CVsForInsertion
@def session.MustFor
@def builder.Insert
@def builder.Comment
@def AutoGenField
@def AutoGenType
--Create
// Create inserts #T# to database
func (m *#T#) Create(ctx #context.Context#) error {
	#CreationMarker#

	cols, values := #helper.CVsForInsertion#(m)
	res, err := #session.MustFor#(ctx, T#T#).Adaptor().Exec(
		ctx,
		#builder.Insert#().Into(
			T#T#,
			#builder.Comment#(#CreateComment#),
		).Values(cols, values...),
	)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil && id > 0 {
		m.#AutoGenField# = #AutoGenType#(id)
	}
	return nil
}
