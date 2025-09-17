package main

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("secret")

func createToken(username string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})
	fmt.Println("the token is ", token)
	tokenString, err := token.SignedString(secretKey)

	if err != nil {
		fmt.Println("Error creating token", err)
		return "", err
	}

	return tokenString, nil
}

func verifyToken(tokenString string) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) {
		return secretKey, nil
	})
	if !token.valid {
		return nil, fmt.Errorf("invalid token")
	}
}

func main() {
	tokened, _ := createToken("John Doe")
	test := verifyToken(tokenString)
	fmt.Println("the token is ", test)
	fmt.Println("the token is ", tokened)
}
