package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuth(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		tokenString := r.Header.Get("Authorization")
		if tokenString == " "{
			http.Error(w,"Missing token",http.StatusUnauthorized)
			return
		}
		tokenString = strings.TrimPrefix(tokenString,"Bearer")

		token,err := jwt.Parse(tokenString,func(t *jwt.Token)(interface{},error){
			if _,ok := t.Method.(*jwt.SigningMethodHAC); !ok{
				return nil,fmt.Errorf("Unexpected signing error")
			}
			return []byte(os.Getenv("JWT_SECRET")),nil
		})

		if err !=nil || !token.valid{
			http.Error(w,"Invalid or expired token",http.StatusUnauthorized)
			return 
		}
		next.ServeHTTP(w,r)
	})
}

