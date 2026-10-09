package dberr

type ValidationType string

const (
	ValidationNotNull       ValidationType = "not_null"
	ValidationCheck         ValidationType = "check"
	ValidationTypeMismatch  ValidationType = "type_mismatch"
	ValidationOutOfRange    ValidationType = "out_of_range"
	ValidationInvalidFormat ValidationType = "invalid_format"

	// ValidationInvalidDefinition indicates that a database object
	// definition (for example a foreign key definition) is invalid.
	ValidationInvalidDefinition ValidationType = "invalid_definition"
)

type ValidationError struct {
	Type       ValidationType
	Table      string
	Column     string
	Constraint string
	Err        error
}

func (e *ValidationError) Error() string {
	msg := "database validation failed"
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

func (e *ValidationError) Unwrap() error {
	return e.Err
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrValidation
}
