package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var inc uint16

func getId() int64 {
	sessionId := time.Now().UnixMilli()<<16 | int64(inc)
	inc++
	return sessionId
}

func createToken() (string, int64) {
	id := getId()

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sid": id,
	})

	token, _ := tok.SignedString([]byte("example_jwt_secret"))

	return token, id
}

func parseToken(token string) (int64, error) {
	tok, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenMalformed
		}
		return []byte("example_jwt_secret"), nil
	})
	if err != nil {
		return 0, err
	}

	if claims, ok := tok.Claims.(jwt.MapClaims); ok && tok.Valid {
		sid := int64(claims["sid"].(float64))
		return sid, nil
	}

	return 0, jwt.ErrTokenMalformed
}

func main() {
	valid := 0

	for i := 0; i < 100; i++ {
		time.Sleep(10 * time.Millisecond)

		token, id := createToken()
		parsedId, err := parseToken(token)
		if err != nil {
			panic(err)
		}

		if id == parsedId {
			valid++
		}
	}

	fmt.Printf("Valid sessions: %d/100\n", valid)
}
