package xdesensitized

import (
	"fmt"
	"testing"
)

func TestHide(t *testing.T) {
	s := "wo men dou shi hao hai zi"
	fmt.Println(Hide(s, 3, 10, 0))
	fmt.Println(Hide(s, 12, 50, 0))

	s = "我们都是好孩子"
	fmt.Println(Hide(s, 2, 5, 0))
	fmt.Println(Hide(s, 2, 50, 0))
	fmt.Println(Hide(s, 20, 50, 0))
}

func TestMobilePhone(t *testing.T) {
	m := "0106000000"
	fmt.Println(MobilePhone(m))
	m = "13145203344"
	fmt.Println(MobilePhone(m))
}

func TestEmail(t *testing.T) {
	email := "112345678@gg.com"
	fmt.Println(Email(email, 1))
}

func TestAddress(t *testing.T) {
	address := "重庆市，渝北区，冉家坝"
	fmt.Println(Address(address, 10))
}

func TestIdCardNum(t *testing.T) {
	idCardNum := "51343620000320711X"
	fmt.Println(IdCardNum(idCardNum, 1, 2))
	fmt.Println(IdCardNum(idCardNum, 3, 0))
}
func TestCustomerName(t *testing.T) {
	fmt.Println(CustomerName("杨海峰"))
	fmt.Println(CustomerName("张远"))
	fmt.Println(CustomerName("Zhang xiao hua"))
	fmt.Println(CustomerName(" Zhang xiao xiao xiao xiao xiao hua "))
}
