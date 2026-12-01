package schema

type PrimaryKey struct {
	name    string
	columns []string
}

func (pk *PrimaryKey) Name() string {
	return pk.name
}

func (pk *PrimaryKey) Columns() []string {
	return pk.columns
}
