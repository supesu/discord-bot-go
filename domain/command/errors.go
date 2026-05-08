package command

import (
	"errors"
	"fmt"
)

type UserFacingError struct {
	Message string
}

func (e *UserFacingError) Error() string { return e.Message }

func Userf(format string, args ...any) error {
	return &UserFacingError{Message: fmt.Sprintf(format, args...)}
}

func IsUserFacing(err error) (*UserFacingError, bool) {
	var ufe *UserFacingError
	if errors.As(err, &ufe) {
		return ufe, true
	}
	return nil, false
}
