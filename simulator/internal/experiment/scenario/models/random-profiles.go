package models

import (
	"fmt"
	"strings"
)

// RandomProfileError replaces the standalone codec's root with the scenario location.
func RandomProfileError(path string, err error) error {
	return fmt.Errorf("%s%s", path, strings.TrimPrefix(err.Error(), "profile"))
}
