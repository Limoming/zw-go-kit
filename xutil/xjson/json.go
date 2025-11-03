package xjson

import (
	"bytes"
	"encoding/json"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
)

func ToStringNoEscapeHtml(js any) (string, error) {
	bf := bytes.NewBuffer([]byte{})
	jsonEncode := json.NewEncoder(bf)
	jsonEncode.SetEscapeHTML(false)
	err := jsonEncode.Encode(js)
	if err != nil {
		return xconstant.EmptyJsonObj, err
	}
	byt := bf.Bytes()
	if len(byt) > 0 {
		return string(byt[0 : len(byt)-1]), nil
	}
	return xconstant.EmptyJsonObj, nil
}

func ToStringNoEscapeHtmlDef(js any) string {
	newJs, _ := ToStringNoEscapeHtml(js)
	return newJs
}
