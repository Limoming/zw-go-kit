package xpdf

import (
	"bytes"
	"context"
	client "github.com/infinitas-plus/zw-go-kit/xclient"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/pkg/errors"
	"io"
	"net/http"
)

type (
	Generator interface {
		Gen(ctx context.Context, html *string) (*Pdf, error)
	}
	api2Pdf struct {
		client *client.RestClient
	}

	wKPdf struct {
	}

	Pdf struct {
		Body          io.Reader
		ContentLength int64
		ContentType   string
	}
)

func NewPdf(client *client.RestClient) Generator {
	return &api2Pdf{client: client}
}

const Key = "b43f2a2c-2d93-4a26-a10b-2a625ab02c4e"

// api2pdf 实现
func (a *api2Pdf) Gen(ctx context.Context, html *string) (*Pdf, error) {
	if len(*html) == 0 {
		return nil, xerror.NewBadRequest("html can not nil")
	}
	data := struct {
		Html        string `json:"html"`
		PageSize    string `json:"pageSize"`
		MarginTop   string `json:"marginTop"`
		Orientation string `json:"orientation"`
		InlinePdf   bool   `json:"inlinePdf"`
	}{
		Html:        *html,
		InlinePdf:   false,
		PageSize:    "A4",
		MarginTop:   "10mm",
		Orientation: "portrait",
	}
	res := struct {
		Pdf string `json:"pdf"`
	}{}
	err := a.client.PostJson(ctx, &client.Request{
		Header: map[string]string{
			"Authorization": Key,
		},
		Uri:  "/chrome/html",
		Data: &data,
		Dest: &res,
	})
	if err != nil {
		return nil, err
	}
	response, err := http.Get(res.Pdf)
	if err != nil {
		xlog.Log().Infof(ctx, "Download pdf error:%+v", err)
		return nil, errors.WithStack(err)
	}
	defer func() {
		err = response.Body.Close()
		if err != nil {
			xlog.Log().Infof(ctx, "Close pdf error:%+v", err)
		}
	}()

	if response.StatusCode != http.StatusOK {
		xlog.Log().Infof(ctx, "Download pdf http code error:%+v", err)
		if err != nil {
			return nil, errors.WithStack(err)
		}
	}
	var buf bytes.Buffer
	_, err = io.Copy(&buf, response.Body)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return &Pdf{
		Body:          &buf,
		ContentLength: response.ContentLength,
		ContentType:   response.Header.Get("Content-Type"),
	}, nil
}

// https://github.com/SebastiaanKlippert/go-wkhtmltopdf 实现
func (a *wKPdf) Gen(ctx context.Context, html *string) (*Pdf, error) {
	xlog.Log().Errorf(ctx, "Not impl")
	return nil, nil
}
