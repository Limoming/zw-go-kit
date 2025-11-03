package robot

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xroutines"
	"io/ioutil"
	"net/http"
	"strings"
)

var sendMsgPrefix = ""

func InitRobotConfig(env string, serviceName xconstant.ServiceName) {
	sendMsgPrefix = fmt.Sprintf("[%s][%s]", env, serviceName.String())
}

type (
	IRobotClient interface {
		// SendMsg 发送消息
		SendMsg(content string) error
		//SendCard  使用 NewCardMsgBuild
		SendCard(cardMsg *CardMsgBuild) error
	}

	FeiShuRobot struct {
		url string
	}
)

// NewRobotMsgClient 飞书机器人客户端
func NewRobotMsgClient(url string) IRobotClient {
	return &FeiShuRobot{
		url: url,
	}
}

func (r *FeiShuRobot) SendBodyJson(bodyJson string) error {
	xroutines.GoSafe(func() {
		client := &http.Client{}
		req, err := http.NewRequest("POST", r.url, strings.NewReader(bodyJson))
		if err != nil {
			xlog.Log().Errorf(context.Background(), "发送飞书失败 [%v]", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		rsp, err := client.Do(req)
		if err != nil {
			xlog.Log().Errorf(context.Background(), "发送飞书失败 [%v]", err)
			return
		}
		defer func() {
			_ = rsp.Body.Close()
		}()
		if rsp.StatusCode != http.StatusOK {
			all, _ := ioutil.ReadAll(rsp.Body)
			xlog.Log().Errorf(context.Background(), "发送飞书失败 [%d] [%s] %s", rsp.StatusCode, string(all), bodyJson)
			return
		}
	})

	return nil
}

func (r *FeiShuRobot) SendMsg(text string) error {
	sendText := text
	if len(text) > 4900 {
		sendText = text[0:4900]
	}

	content := make(map[string]string, 5)
	content["text"] = sendMsgPrefix + sendText

	body := make(map[string]interface{}, 5)
	body["msg_type"] = "text"
	body["content"] = content
	bodyJson, _ := json.Marshal(body)

	return r.SendBodyJson(string(bodyJson))
}

// SendCard 发送飞书卡片  使用 NewCardMsgBuild
func (r *FeiShuRobot) SendCard(cardMsg *CardMsgBuild) error {
	defer xroutines.Recover()
	bodyJson, _ := json.Marshal(cardMsg.build(sendMsgPrefix))
	return r.SendBodyJson(string(bodyJson))
}
