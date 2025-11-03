package robot

import (
	"github.com/infinitas-plus/zw-go-kit/xenv"
)

var Robot IRobotClient

func InitDefaultRobot(url string) {
	Robot = NewRobotMsgClient(url)
}

func init() {
	if xenv.Production() {
		InitDefaultRobot("https://open.feishu.cn/open-apis/bot/v2/hook/6b359b0e-b996-4564-b2cd-05324c1d36b0")
	} else {
		InitDefaultRobot("https://open.feishu.cn/open-apis/bot/v2/hook/cc99925b-8df0-4bab-a989-800565abf74e")
	}
}
