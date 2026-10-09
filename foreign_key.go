package dberr

type ForeignKeyError struct {
	Table            string
	Column           string
	Constraint       string
	ReferencedTable  string
	ReferencedColumn string
	Err              error
}

func (e *ForeignKeyError) Error() string {
	msg := "foreign key violation"
	if e.Table != "" {
		msg += ", table=" + e.Table
	}
	if e.Column != "" {
		msg += ", column=" + e.Column
	}
	if e.Constraint != "" {
		msg += ", constraint=" + e.Constraint
	}
	if e.ReferencedTable != "" {
		msg += ", referenced table=" + e.ReferencedTable
	}
	if e.ReferencedColumn != "" {
		msg += ", referenced column=" + e.ReferencedColumn
	}
	return msg
}

func (e *ForeignKeyError) Unwrap() error {
	return e.Err
}

func (e *ForeignKeyError) Is(target error) bool {
	return target == ErrForeignKey
}
