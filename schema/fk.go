package schema

type ForeignKey struct {
	name        string
	fromColumns []string
	toTable     string
	toColumns   []string
}

func (fk *ForeignKey) Name() string {
	return fk.name
}

func (fk *ForeignKey) FromColumns() []string {
	return fk.fromColumns
}

func (fk *ForeignKey) ToTable() string {
	return fk.toTable
}

func (fk *ForeignKey) ToColumns() []string {
	return fk.toColumns
}
