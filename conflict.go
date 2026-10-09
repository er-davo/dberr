package dberr

type ConflictType string

const (
	ConflictUnique    ConflictType = "unique"
	ConflictExclusion ConflictType = "exclusion"
)

type ConflictError struct {
	Type       ConflictType
	Table      string
	Column     string
	Constraint string
	Err        error
}

func (e *ConflictError) Error() string {
	msg := "database conflict"
	if e.Type != "" {
		msg += ", type=" + string(e.Type)
	}
	if e.Table != "" {
		msg += ", table=" + e.Table
	}
	if e.Column != "" {
		msg += ", column=" + e.Column
	}
	if e.Constraint != "" {
		msg += ", constraint=" + e.Constraint
	}
	return msg
}

func (e *ConflictError) Unwrap() error {
	return e.Err
}

func (e *ConflictError) Is(target error) bool {
	return target == ErrConflict
}
