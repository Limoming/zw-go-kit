package xroute

import (
	"fmt"
	"io"
	"net/url"

	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/infinitas-plus/zw-go-kit/xerror"
)

type Method string

const (
	POST   Method = "POST"
	PUT    Method = "PUT"
	GET    Method = "GET"
	DELETE Method = "DELETE"
)

type Router struct {
	Method  Method
	Path    string
	Handler func(ctx http.Context) error
}

type FileWrite interface {
	Write(w io.Writer) error
}

func SetDownloadHeader(ctx http.Context, fileName string) {
	ctx.Response().Header().Add("Content-Type", "application/octet-stream")
	// ctx.Response().Header().Add("Content-Disposition", "attachment; filename="+url.QueryEscape(fileName))
	ctx.Response().Header().Add("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`,
        url.QueryEscape(fileName), // ASCII 文件名
        url.QueryEscape(fileName), // UTF-8 文件名
    ))
	ctx.Response().Header().Add("Content-Transfer-Encoding", "binary")
	ctx.Response().Header().Add("Cache-Control", "no-cache")
}

func Download(ctx http.Context, fileFunc func() (FileWrite, string, error)) error {
	f, fileName, err := fileFunc()
	if err != nil {
		errMsg := err.Error()
		if xerror.FromError(err).Code == 400 {
			errMsg = xerror.FromError(err).Message
		}
		return ctx.JSON(400, errMsg)
	}
	SetDownloadHeader(ctx, fileName)
	err = f.Write(ctx.Response())
	if err != nil {
		return ctx.JSON(400, err.Error())
	}
	return nil
}
