package xi18n

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"strings"
)

var open bool
var bundle *i18n.Bundle

func opened() bool {
	return open
}

func msgValue(msg string) string {
	return strings.ReplaceAll(msg, "\\n", "\n")
}
func InitI18n(tags ...language.Tag) {
	open = true

	languages := getTags(tags...)
	xconstant.InitLang(languages[0], languages)

	bundle = i18n.NewBundle(xconstant.DefaultLang())
	bundle.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)

	for _, l := range languages {
		path := xenv.Workdir() + fmt.Sprintf("/i18n/locales/%s.yaml", l.String())
		buf, err := ioutil.ReadFile(path)
		if err != nil {
			panic(err)
		}
		messageFile, err := i18n.ParseMessageFileBytes(buf, path, map[string]i18n.UnmarshalFunc{
			"yaml": yaml.Unmarshal,
		})
		if err != nil {
			panic(err)
		}
		messages := messageFile.Messages
		for _, message := range messages {
			message.Other = msgValue(message.Other)
		}
		if err := bundle.AddMessages(messageFile.Tag, messages...); err != nil {
			panic(err)
		}
	}
}

func getTags(tags ...language.Tag) []language.Tag {
	if len(tags) > 0 {
		return tags
	}
	return []language.Tag{
		language.SimplifiedChinese,
		language.English,
	}
}
