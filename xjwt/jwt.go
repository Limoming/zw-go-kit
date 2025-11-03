package xjwt

import (
	"encoding/json"
	"github.com/dgrijalva/jwt-go"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"time"
)

func EncodeJWT(payload interface{}, secret string, exp time.Duration) (string, time.Time, error) {
	payloadJson, err := json.Marshal(payload)
	if err != nil {
		return "", time.Now(), err
	}

	expTime := time.Now().Add(exp)
	atClaims := jwt.MapClaims{}
	atClaims["exp"] = expTime.Unix()
	atClaims["iat"] = time.Now().Unix()
	atClaims["payload"] = string(payloadJson)
	at := jwt.NewWithClaims(jwt.SigningMethodHS512, atClaims)
	token, err := at.SignedString([]byte(secret))
	if err != nil {
		return "", time.Now(), err
	}

	return token, expTime, nil
}

func DecodeJWT(tokenStr string, secret string, data interface{}) error {
	jwtJson, err := DecodeJWTJson(tokenStr, secret)
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(jwtJson), data)
}

func DecodeJWTJson(tokenStr string, secret string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, xerror.NewTokenInvalid(xerror.TokenInvalid)
		}
		return []byte(secret), nil
	})
	if err != nil {
		if ve, ok := err.(*jwt.ValidationError); ok { //nolint:errorlint
			if ve.Errors == jwt.ValidationErrorExpired {
				return "", xerror.NewTokenExpired(xerror.TokenExpired)
			}
		}
		return "", err //nolint:wrapcheck
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", xerror.NewTokenInvalid(xerror.TokenInvalid)
	}
	err = claims.Valid()
	if err != nil {
		return "", xerror.NewTokenExpired(xerror.TokenExpired)
	}
	return claims["payload"].(string), nil
}
