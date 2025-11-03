package xurl

import (
	"net/url"
)

func SetQueryParams(reqUrl string, params map[string]string) string {
	return SetQueryParamsExist(reqUrl, params, func(old string, newValue string) string {
		return newValue
	})
}
func SetQueryParamsExist(reqUrl string, params map[string]string, existFunc func(old string, newValue string) string) string {
	if len(reqUrl) == 0 {
		return ""
	}
	parseUrl, parseUrlErr := url.Parse(reqUrl)
	if parseUrlErr != nil {
		return ""
	}
	if len(parseUrl.Host) == 0 {
		return ""
	}
	if len(params) == 0 {
		return reqUrl
	}
	queryParams := parseUrl.Query()
	for k, v := range params {
		if old := queryParams.Get(k); len(old) > 0 {
			queryParams.Set(k, existFunc(old, v))
		} else {
			queryParams.Set(k, v)
		}
	}
	parseUrl.RawQuery = queryParams.Encode()
	return parseUrl.String()

}

func OverwriteQueryParamsToUrl(reqUrl *url.URL, params url.Values) string {
	if reqUrl == nil {
		return ""
	}
	if params != nil {
		reqUrl.RawQuery = params.Encode()
	}
	return reqUrl.String()
}
