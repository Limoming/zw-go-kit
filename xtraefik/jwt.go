package xtraefik

import (
	"encoding/json"
	"github.com/dgrijalva/jwt-go"
)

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
			return nil, NewTokenInvalid(ReasonTokenInvalid)
		}
		return []byte(secret), nil
	})
	if err != nil {
		if ve, ok := err.(*jwt.ValidationError); ok { //nolint:errorlint
			if ve.Errors == jwt.ValidationErrorSignatureInvalid {
				// 签名的Secret与验证签名的Secret不匹配
				// 可能原因同一环境，签发与验签未匹配
				// 或者，来自于不同环境的token
				return "", NewTokenInvalid(ReasonTokenNotMatch)
			}
			if ve.Errors == jwt.ValidationErrorExpired {
				return "", NewTokenExpired(ReasonTokenExpired)
			}
		}
		return "", err //nolint:wrapcheck
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", NewTokenInvalid(ReasonTokenInvalid)
	}
	err = claims.Valid()
	if err != nil {
		return "", NewTokenExpired(ReasonTokenExpired)
	}
	return claims["payload"].(string), nil
}
