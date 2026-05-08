package service

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("supersecretkey") 
//there are three layers of jwt: header, payload and signature, the header contains the algorithm used to sign the token, the payload contains the claims and the signature is the result of signing the header and payload with the secret key

func GenerateToken(userID int) (string, error) { //jwt is a authentication token that contains user information and is signed with a secret key, it's statless

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(), //token expires in 24 hours
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) 
	return token.SignedString(secret) 
}
