package xutil

import (
	"bytes"
	"fmt"
	"github.com/pkg/errors"
	"io"
	"net/http"
)

func DownloadFromUrl(url string) (*bytes.Buffer, error) {
	b, _, err := DownloadFromUrlHeader(url, map[string]string{})
	return b, err
}
func DownloadFromUrlHeader(url string, header map[string]string) (*bytes.Buffer, string, error) {
	return DownloadFromClientUrlHeader(http.DefaultClient, url, header)
}
func DownloadFromClientUrlHeader(client *http.Client, url string, header map[string]string) (*bytes.Buffer, string, error) {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, "", errors.WithStack(err)
	}
	if nil != header {
		for k, v := range header {
			request.Header.Set(k, v)
		}
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, "", errors.WithStack(err)
	}
	defer func(response *http.Response) {
		_ = response.Body.Close()
	}(response)
	if response.StatusCode != http.StatusOK {
		return nil, "", errors.New(fmt.Sprintf("Download url:%s fail", url))
	}
	contextType := response.Header.Get("Content-Type")
	var buf bytes.Buffer
	_, err = io.Copy(&buf, response.Body)
	if err != nil {
		return nil, "", errors.WithStack(err)
	}
	return &buf, contextType, nil
}
