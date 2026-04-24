package gerror

import (
	"errors"
	"fmt"
)

type Code string

const (
	CodeInvalidArgument Code = "invalid_argument"
	CodeInvalidConfig   Code = "invalid_config"
	CodeInvalidMessage  Code = "invalid_message"
	CodeNotFound        Code = "not_found"
	CodeConflict        Code = "conflict"
	CodeIO              Code = "io"
	CodeParse           Code = "parse"
	CodeStorage         Code = "storage"
	CodeInternal        Code = "internal"
)

type Error struct {
	Code    Code
	Op      string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	switch {
	case e.Op != "" && e.Message != "" && e.Err != nil:
		return fmt.Sprintf("%s: %s: %v", e.Op, e.Message, e.Err)
	case e.Op != "" && e.Message != "":
		return fmt.Sprintf("%s: %s", e.Op, e.Message)
	case e.Op != "" && e.Err != nil:
		return fmt.Sprintf("%s: %v", e.Op, e.Err)
	case e.Message != "" && e.Err != nil:
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	case e.Message != "":
		return e.Message
	case e.Err != nil:
		return e.Err.Error()
	default:
		return string(e.Code)
	}
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	if !ok {
		return false
	}
	if other.Code != "" && e.Code != other.Code {
		return false
	}
	if other.Op != "" && e.Op != other.Op {
		return false
	}
	if other.Message != "" && e.Message != other.Message {
		return false
	}
	return true
}

func E(code Code, op string, message string, err error) error {
	if err == nil && message == "" {
		return &Error{Code: code, Op: op}
	}
	if err != nil {
		var structured *Error
		if errors.As(err, &structured) {
			if code == "" {
				code = structured.Code
			}
			if op == "" {
				op = structured.Op
			}
			if message == "" {
				message = structured.Message
			}
		}
	}
	return &Error{Code: code, Op: op, Message: message, Err: err}
}

func WithCode(err error, code Code) error {
	if err == nil {
		return nil
	}
	return E(code, "", "", err)
}

func WithOp(err error, op string) error {
	if err == nil {
		return nil
	}
	return E("", op, "", err)
}

func WithMessage(err error, message string) error {
	if err == nil {
		return nil
	}
	return E("", "", message, err)
}

func IsCode(err error, code Code) bool {
	var target *Error
	if !errors.As(err, &target) {
		return false
	}
	return target.Code == code
}
