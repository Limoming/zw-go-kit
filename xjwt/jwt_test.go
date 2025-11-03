package xjwt

import (
	"encoding/json"
	"fmt"
	"github.com/dgrijalva/jwt-go"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
	"testing"
	"time"
)

type X struct {
	CourierId string `json:"courierId,omitempty"`
	CityId    string `json:"cityId,omitempty"`
}

func TestJWT(t *testing.T) {
	secret := "1234567890"
	payloadMap := X{
		CourierId: "111",
		CityId:    "123",
	}
	token, _, err := EncodeJWT(payloadMap, secret, 10*time.Minute)
	assert.Nil(t, err)

	var payload2Map X
	err = DecodeJWT(token, secret, &payload2Map)

	assert.Nil(t, err)
	assert.Equal(t, payloadMap.CourierId, payload2Map.CourierId)
	assert.Equal(t, payloadMap.CityId, payload2Map.CityId)
}

func TestJWT2(t *testing.T) {
	secret := "1234567890"
	payloadMap := "1234"
	token, _, err := EncodeJWT(payloadMap, secret, 10*time.Minute)
	assert.Nil(t, err)

	var payload2Map string
	err = DecodeJWT(token, secret, &payload2Map)

	assert.Nil(t, err)
	assert.Equal(t, payloadMap, payload2Map)
}
func TestJWT3(t *testing.T) {
	var x interface{}
	x2 := x.(string)

	fmt.Println(x2)
}

func TestJWT4(t *testing.T) {
	fmt.Println(time.Now().UnixMilli())
}
func TestJWT5(t *testing.T) {
	password := "123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg123456wqewqewqeqwewqdfkhdkfghdfhglofhgherlfghlihfgheoighoerhgoheropgheworphgopwerhgophweropghowepirhgoipehwrgerwg"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 14)
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return
	}
}

func TestJWT6(t *testing.T) {
	all := []byte{131, 42, 14, 39, 199, 34, 173, 62, 163, 162, 70, 0, 175, 93, 177, 8, 216, 86, 99, 11, 112, 45, 235, 225}
	atClaims := jwt.MapClaims{}
	atClaims["rid"] = 151336514452717568
	at := jwt.NewWithClaims(jwt.SigningMethodHS512, atClaims)
	token2, err := at.SignedString(all)

	fmt.Println(token2)

	r := "eyJhbGciOiJIUzUxMiIsImV4cCI6MTc0Njg3NzM0MywiaWF0IjoxNjU4NDAzNzQzfQ.eyJyaWQiOjYzLCJjcmVhdGVfdGltZSI6IjIwMjIuMDcuMjEgMTE6NDI6MjMifQ.p-ZW97XB73ls9-K4HZmuZIxeJEokYIA_RVDx_wT7H0UKB4Vp3FxSvbf7BY94ACDzVuqW0mktT0rFsDIeB7Qxuw"
	token, err := jwt.Parse(r, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, xerror.NewTokenInvalid(xerror.TokenInvalid)
		}
		return all, nil
	})
	if err != nil {
		panic(err)
	}
	claims, _ := token.Claims.(jwt.MapClaims)
	x, _ := json.Marshal(claims)
	fmt.Println(string(x))

}
