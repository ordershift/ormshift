package schema

type UniqueConstraint struct {
	name    string
	columns []string
}

func (uc *UniqueConstraint) Name() string {
	return uc.name
}

func (uc *UniqueConstraint) Columns() []string {
	return uc.columns
}
