package xcity

import (
	"github.com/duke-git/lancet/v2/slice"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
)

type BaseCity struct {
	CountryId          string
	CountryCode        string
	CountryCallingCode string
	Currency           string
	CurrencySymbol     string
	CurrencySymbolAbbr string
	DistanceUnit       string
	Timezone           string
	GeoCountryAbbr     string
}

var BaseCityMy = &BaseCity{
	CountryId:          xconstant.CountryIdMY,
	CountryCode:        xconstant.CountryIdMY,
	CountryCallingCode: "60",
	Currency:           "MYR",
	CurrencySymbol:     "M.$",
	CurrencySymbolAbbr: "RM",
	DistanceUnit:       "km",
	Timezone:           "Asia/Kuala_Lumpur",
	GeoCountryAbbr:     "MY",
}

var BaseCityUs = &BaseCity{
	CountryId:          xconstant.CountryIdUS,
	CountryCode:        xconstant.CountryIdUS,
	CountryCallingCode: "1",
	Currency:           "USD",
	CurrencySymbol:     "$",
	CurrencySymbolAbbr: "$",
	DistanceUnit:       "mi",
	Timezone:           "America/Los_Angeles",
	GeoCountryAbbr:     "US",
}

var MyCities = []string{
	xconstant.CityIdMYDefault, xconstant.CityIdMYMentakab, xconstant.CityIdMYJohorBahru, xconstant.CityIdMYTaiping,
	xconstant.CityIdMYMuar, xconstant.CityIdMYSibu, xconstant.CityIdMYMalacca, xconstant.CityIdMYSeremban,
	xconstant.CityIdMYKuantan, xconstant.CityIdMYNilai, xconstant.CityIdMYKluang, xconstant.CityIdMYPenang,
}

var UsCities = []string{xconstant.CityIdUSLosAngeles}

var AllCities = append(MyCities, UsCities...)

func BaseCityInfo(cityId string) *BaseCity {
	if slice.Contain(MyCities, cityId) {
		return BaseCityMy
	}

	if cityId == xconstant.CityIdUSLosAngeles {
		return BaseCityUs
	}

	return nil
}

func BaseCityInfoByCountryId(countryId string) *BaseCity {
	if countryId == xconstant.CountryIdMY {
		return BaseCityMy
	}

	if countryId == xconstant.CountryIdUS {
		return BaseCityUs
	}

	return nil
}
