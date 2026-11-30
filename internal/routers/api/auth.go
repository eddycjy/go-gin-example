package api

import (
	"net/http"

	"github.com/astaxie/beego/validation"
	"github.com/gin-gonic/gin"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
	"github.com/EDDYCJY/go-gin-example/internal/service/auth"
	"github.com/EDDYCJY/go-gin-example/internal/web"
)

type authForm struct {
	Username string `valid:"Required; MaxSize(50)"`
	Password string `valid:"Required; MaxSize(50)"`
}

// @Summary Get Auth
// @Produce  json
// @Param username query string true "userName"
// @Param password query string true "password"
// @Success 200 {object} web.Response
// @Failure 500 {object} web.Response
// @Router /auth [get]
func GetAuth(c *gin.Context) {
	appG := web.Gin{C: c}
	valid := validation.Validation{}

	username := c.PostForm("username")
	password := c.PostForm("password")

	a := authForm{Username: username, Password: password}
	ok, _ := valid.Valid(&a)

	if !ok {
		web.MarkErrors(valid.Errors)
		appG.Response(http.StatusBadRequest, errcode.INVALID_PARAMS, nil)
		return
	}

	authService := auth.Auth{Username: username, Password: password}
	isExist, err := authService.Check()
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_AUTH_CHECK_TOKEN_FAIL, nil)
		return
	}

	if !isExist {
		appG.Response(http.StatusUnauthorized, errcode.ERROR_AUTH, nil)
		return
	}

	token, err := auth.GenerateToken(username, password)
	if err != nil {
		appG.Response(http.StatusInternalServerError, errcode.ERROR_AUTH_TOKEN, nil)
		return
	}

	appG.Response(http.StatusOK, errcode.SUCCESS, map[string]string{
		"token": token,
	})
}
