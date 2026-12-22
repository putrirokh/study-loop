package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"

	"github.com/putrirokh/study-loop/model"
)

func Auth() gin.HandlerFunc {
	return gin.HandlerFunc(func(ctx *gin.Context) {
		cookie, err := ctx.Request.Cookie("session_token")
		if err != nil {
			// JSON API clients get 401; browser navigations get
			// redirected to the login page (see ADR-0001).
			if strings.Contains(ctx.GetHeader("Content-Type"), "application/json") {
				ctx.AbortWithStatus(http.StatusUnauthorized)
			} else {
				ctx.Header("Location", "/login")
				ctx.AbortWithStatus(http.StatusSeeOther)
			}
			return
		}

		claims := &model.Claims{}
		token, err := jwt.ParseWithClaims(cookie.Value, claims, func(t *jwt.Token) (interface{}, error) {
			return model.JwtKey, nil
		})

		if err != nil {
			ctx.AbortWithStatus(http.StatusBadRequest)
			return
		}

		if !token.Valid {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		ctx.Set("id", claims.UserID)
		ctx.Next()
	})
}
