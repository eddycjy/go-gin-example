package jwt

import (
	"net/http"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"

	"github.com/EDDYCJY/go-gin-example/internal/errcode"
	"github.com/EDDYCJY/go-gin-example/internal/service/auth"
)

// JWT is jwt middleware
func JWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		var code int
		var data interface{}

		code = errcode.SUCCESS
		token := c.Query("token")
		if token == "" {
			code = errcode.INVALID_PARAMS
		} else {
			_, err := auth.ParseToken(token)
			if err != nil {
				switch err.(*jwt.ValidationError).Errors {
				case jwt.ValidationErrorExpired:
					code = errcode.ERROR_AUTH_CHECK_TOKEN_TIMEOUT
				default:
					code = errcode.ERROR_AUTH_CHECK_TOKEN_FAIL
				}
			}
		}

		if code != errcode.SUCCESS {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": code,
				"msg":  errcode.GetMsg(code),
				"data": data,
			})

			c.Abort()
			return
		}

		c.Next()
	}
}
