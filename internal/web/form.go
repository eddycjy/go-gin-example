package web

import (
	"github.com/astaxie/beego/validation"
	"github.com/gin-gonic/gin"
	"net/http"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
)

// BindAndValid binds and validates data
func BindAndValid(c *gin.Context, form interface{}) (int, int) {
	err := c.Bind(form)
	if err != nil {
		return http.StatusBadRequest, errcode.INVALID_PARAMS
	}

	valid := validation.Validation{}
	check, err := valid.Valid(form)
	if err != nil {
		return http.StatusInternalServerError, errcode.ERROR
	}
	if !check {
		MarkErrors(valid.Errors)
		return http.StatusBadRequest, errcode.INVALID_PARAMS
	}

	return http.StatusOK, errcode.SUCCESS
}
