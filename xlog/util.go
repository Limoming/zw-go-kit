package xlog

import (
	"encoding/json"
	"github.com/go-kratos/kratos/v2/encoding"
	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"
	"strconv"
)

var ktJson = encoding.GetCodec("json")

func toJsonStrE(data interface{}) (string, error) {
	if data == nil {
		return "", nil
	}
	switch s := data.(type) {
	case string:
		return s, nil
	case bool:
		return strconv.FormatBool(s), nil
	case float64:
		return strconv.FormatFloat(s, 'f', -1, 64), nil
	case float32:
		return strconv.FormatFloat(float64(s), 'f', -1, 32), nil
	case int:
		return strconv.Itoa(s), nil
	case int64:
		return strconv.FormatInt(s, 10), nil
	case int32:
		return strconv.Itoa(int(s)), nil
	case int16:
		return strconv.FormatInt(int64(s), 10), nil
	case int8:
		return strconv.FormatInt(int64(s), 10), nil
	case uint:
		return strconv.FormatUint(uint64(s), 10), nil
	case uint64:
		return strconv.FormatUint(s, 10), nil
	case uint32:
		return strconv.FormatUint(uint64(s), 10), nil
	case uint16:
		return strconv.FormatUint(uint64(s), 10), nil
	case uint8:
		return strconv.FormatUint(uint64(s), 10), nil
	}

	if _, ok := data.(proto.Message); ok {
		marshal, err := ktJson.Marshal(data)
		if err != nil {
			return "", errors.WithStack(err)
		}
		return string(marshal), nil
	}

	marshal, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(marshal), nil
}

func toJsonStr(data interface{}) string {
	str, _ := toJsonStrE(data)
	return str
}
