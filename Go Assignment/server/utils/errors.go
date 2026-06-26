package utils

import (
	"errors"

	"gorm.io/gorm"
)

func ParseDBError(err error) string {

	if err == nil {
		return ""
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "Record not found"
	}

	return err.Error()
}
