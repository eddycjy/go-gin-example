package web

import (
	"github.com/astaxie/beego/validation"

	"github.com/EDDYCJY/go-gin-example/internal/logging"
)

// MarkErrors logs error logs
func MarkErrors(errors []*validation.Error) {
	for _, err := range errors {
		logging.Info(err.Key, err.Message)
	}

	return
}
