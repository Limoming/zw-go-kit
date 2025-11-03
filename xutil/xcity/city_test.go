package xcity

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"testing"
)

func TestCity(t *testing.T) {
	c1 := BaseCityInfo(xconstant.CityIdMYDefault)
	fmt.Println(c1)
}

func TestAllCity(t *testing.T) {
	a := AllCities
	fmt.Println(a)
}
