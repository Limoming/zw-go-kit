package xcity

import (
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xi18n"
)

type BaseCountry struct {
	CountryId      string
	CountryCode    string
	Name           *xi18n.I18nResource
	CallingCode    string
	Currency       string
	GeoCountryAbbr string
}

var CountryMY = &BaseCountry{
	CountryId:      xconstant.CountryIdMY,
	CountryCode:    xconstant.CountryIdMY,
	CallingCode:    "60",
	Currency:       "MYR",
	GeoCountryAbbr: "MY",
	Name: &xi18n.I18nResource{
		ZH: "马来西亚",
		EN: "Malaysia",
	},
}
var CountryCN = &BaseCountry{
	CountryId:      xconstant.CountryIdCN,
	CountryCode:    xconstant.CountryIdCN,
	CallingCode:    "86",
	Currency:       "CNY",
	GeoCountryAbbr: "CN",
	Name: &xi18n.I18nResource{
		ZH: "中国",
		EN: "China",
	},
}
var CountryUS = &BaseCountry{
	CountryId:      xconstant.CountryIdUS,
	CountryCode:    xconstant.CountryIdUS,
	CallingCode:    "1",
	Currency:       "USD",
	GeoCountryAbbr: "US",
	Name: &xi18n.I18nResource{
		ZH: "美国",
		EN: "United States",
	},
}

func BaseCountryInfo(countryId string) *BaseCountry {
	switch countryId {
	case xconstant.CountryIdMY:
		return CountryMY
	case xconstant.CountryIdCN:
		return CountryCN
	case xconstant.CountryIdUS:
		return CountryUS
	}
	return nil
}
