package xutil

import (
	"encoding/json"
	"github.com/go-kratos/kratos/v2/encoding"
	pkgerrors "github.com/pkg/errors"
	"google.golang.org/protobuf/proto"
)

var ktJson = encoding.GetCodec("json")

func ToJsonStrE(data interface{}) (string, error) {
	if _, ok := data.(proto.Message); ok {
		marshal, err := ktJson.Marshal(data)
		if err != nil {
			return "", pkgerrors.WithStack(err)
		}
		return string(marshal), nil
	}

	marshal, err := ktJson.Marshal(data)
	if err == nil {
		return string(marshal), nil
	}
	marshal, err = json.Marshal(data)
	if err == nil {
		return string(marshal), nil
	}
	return "", pkgerrors.WithStack(err)
}

func ToJsonStr(data interface{}) string {
	str, _ := ToJsonStrE(data)
	return str
}
