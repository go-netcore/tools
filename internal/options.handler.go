package internal

import (
	"fmt"
	"os"
)

type InitOptionsHandler struct {
	_d    string
	_view bool
}

func (t *InitOptionsHandler) Ctor() {
	t._d = ""
	t._view = false
}

func (t *InitOptionsHandler) Get() context {
	defer t.Ctor()
	return context{t._d, t._view}
}

func (t *InitOptionsHandler) name(dest string) error {
	if err := validateProjectName(dest); err != nil {
		return err
	}
	if _, err := os.Stat(dest); err == nil || !os.IsNotExist(err) {
		return fmt.Errorf("error: the project [%s] already exists", dest)
	}
	t._d = dest
	return nil
}

func (t *InitOptionsHandler) view(string) error {
	t._view = true
	return nil
}
