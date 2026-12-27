package validator

import "github.com/amarnathdbg101-coder/gox/validx"

type ValidationErrors = validx.ValidationErrors

func Struct(target any) error {
	return validx.Struct(target)
}
