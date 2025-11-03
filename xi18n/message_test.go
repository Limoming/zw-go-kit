package xi18n

import (
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"testing"
)

func initI18n() {
	open = true
	bundle = i18n.NewBundle(language.SimplifiedChinese)
	bundle.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)

	languages := getTags()
	for _, l := range languages {
		path := xenv.Workdir() + fmt.Sprintf("/t/i18n/locales/%s.yaml", l.String())
		buf, err := ioutil.ReadFile(path)
		if err != nil {
			panic(err)
		}
		messageFile, err := i18n.ParseMessageFileBytes(buf, path, map[string]i18n.UnmarshalFunc{
			"yaml": yaml.Unmarshal,
		})
		messages := messageFile.Messages
		for _, message := range messages {
			message.Other = msgValue(message.Other)
		}
		if err := bundle.AddMessages(messageFile.Tag, messages...); err != nil {
			panic(err)
		}
	}
}
func Test_Message(t *testing.T) {
	initI18n()
	fmt.Println("------")
	fmt.Println("------")
	fmt.Println("------")

	msg := MsgLangWithValue(language.English, "order.hello", map[string]interface{}{"Name": "sxx", "Age": "222"})
	fmt.Println(msg)
	msg2 := MsgLangWithValue(language.SimplifiedChinese, "order.hello", map[string]interface{}{"Name": "sxx", "Age": "222"})
	fmt.Println(msg2)
}

func Test_Message2(t *testing.T) {
	fmt.Println(language.English)
	fmt.Println(language.SimplifiedChinese)
	fmt.Println(language.SimplifiedChinese.String())
	fmt.Println("------")

}
