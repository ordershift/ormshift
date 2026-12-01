package schema

// Index is an index of a table. It is not part of CREATE TABLE: create it with
// SQLBuilder.CreateIndex after the table exists.
type Index struct {
	name    string
	columns []string
	unique  bool
}

func (ix *Index) Name() string {
	return ix.name
}

func (ix *Index) Columns() []string {
	return ix.columns
}

// Unique reports whether the index rejects duplicate values.
func (ix *Index) Unique() bool {
	return ix.unique
}
