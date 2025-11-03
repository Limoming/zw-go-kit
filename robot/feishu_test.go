package robot

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"testing"
	"time"
)

func TestFeiShuRobot(t *testing.T) {
	robot := NewRobotMsgClient("https://open.feishu.cn/open-apis/bot/v2/hook/cc99925b-8df0-4bab-a989-800565abf74e")

	msg := make(map[string]string)
	msg["i1"] = "我是芬儿"
	msg["i2"] = "我测试飞书"

	marshal, _ := json.Marshal(msg)
	err := robot.SendMsg(string(marshal))
	if err != nil {
		t.Error(err)
	}

	time.Sleep(time.Second * time.Duration(3))
	t.Log("发送成功")
}

func TestFeiShuCard1(t *testing.T) {
	robot := NewRobotMsgClient("https://open.feishu.cn/open-apis/bot/v2/hook/9be60a3f-7fd9-44b9-8c56-ecefd1956f62")

	err := robot.SendCard(NewCardMsgBuild(context.Background()).
		TitleColorGrey("我是芬，标题测试 Grey").
		//TitleColorGreen("我是芬，标题测试").
		//TitleColorOrange("我是芬，标题测试").
		//TitleColorRed("我是芬，标题测试").
		//TitleColorGrey("我是芬，标题测试").
		AddElementMarkdown("**加粗** 我是内容 <a href=\"http://www.baidu.com\">我是超链接<a>").
		AddElementButton("我是单个按钮", "http://www.baidu.com").
		AddElementDivText("我是普通文本").
		AddElementDivMd("我是普通文本md").
		AddNote("我是次要信息1").
		AddNote("我是次要信息2").
		AddNote("我是次要信息3").
		AddNote("我是次要信息4").
		AddElementButtons(NewElementButtonBuild().
			AddElementButton("我是多个按钮1", "http://www.baidu.com").
			AddElementButtonPrimary("我是多个按钮2", "http://www.baidu.com").
			AddElementButtonDanger("我是多个按钮3", "http://www.baidu.com").
			AddElementButton("我是多个按钮4", "http://www.baidu.com")).
		AddElementHr().
		AddNote("我是分割线之后的文本"))

	if err != nil {
		t.Error(err)
	}

	time.Sleep(time.Second * time.Duration(3))
	t.Log("发送成功")
}

func TestFeiShuCard2(t *testing.T) {
	//robot := NewRobotMsgClient("https://open.feishu.cn/open-apis/bot/v2/hook/cc99925b-8df0-4bab-a989-800565abf74e")
	robot := NewRobotMsgClient("https://open.feishu.cn/open-apis/bot/v2/hook/fe09fcb1-1d80-456c-ae57-82b02cf25df6")

	err := robot.SendCard(NewCardMsgBuild(context.Background()).
		TitleColorRed("[%s]有新订单了，商家未登录过").
		AddElementMarkdown("**订单号** %s").
		AddElementMarkdown("**商家id** %s").
		AddElementHr().
		AddNote("请及时处理"))

	if err != nil {
		t.Error(err)
	}

	time.Sleep(time.Second * time.Duration(3))
	t.Log("发送成功")
}

func TestFeiShuTable(t *testing.T) {
	robot := NewRobotMsgClient("https://open.feishu.cn/open-apis/bot/v2/hook/cc99925b-8df0-4bab-a989-800565abf74e")

	rows := [][]interface{}{
		{
			"飞书消息卡片是飞书中的",
			NewTableDataTypeOptionBuild().
				AddDataTypeOptionContent("S1", "Green").
				AddDataTypeOptionContent("S2", "Red").
				AddDataTypeOptionContent("S3", "").
				Build(),
			13,
			"2年",
		},
		{
			"飞书消息卡片是飞书中的",
			NewTableDataTypeOptionBuild().
				AddDataTypeOptionContent("S1", "Green").
				AddDataTypeOptionContent("S2", "Red").
				AddDataTypeOptionContent("S3", "").
				Build(),
			13,
			"2年",
		},
	}

	err := robot.SendCard(NewCardMsgBuild(context.Background()).
		TitleColorGreen("Table 测试").
		AddElementMarkdown(fmt.Sprintf("**Merchant ID** %s", "M1232434")).
		AddElementMarkdown(fmt.Sprintf("**Merchant ID** %s", "M1232434")).
		AddElementTable(
			[]*CardMsgElementTableTitle{
				{
					DisplayName: "客户名称",
					Width:       "",
					DataType:    "",
				},
				{
					DisplayName: "客户规模",
					Width:       "",
					DataType:    xconstant.FeiShuDataTypeOptions,
				},
				{
					DisplayName: "ARR(万元)",
					Width:       "",
					DataType:    "",
				},
				{
					DisplayName: "签约年限",
					Width:       "",
					DataType:    "",
				},
			}, rows),
	)
	if err != nil {
		t.Error(err)
		return
	}

	time.Sleep(time.Second * time.Duration(3))
	t.Log("发送成功")

}

func TestFeiShuTableFunc(t *testing.T) {

	robot := NewRobotMsgClient("https://open.feishu.cn/open-apis/bot/v2/hook/cc99925b-8df0-4bab-a989-800565abf74e")

	rows := []interface{}{
		"飞书消息卡片是飞书中的",
		NewTableDataTypeOptionBuild().
			AddDataTypeOptionContent("S1", "Green").
			AddDataTypeOptionContent("S2", "Red").
			AddDataTypeOptionContent("S3", "").
			Build(),
		13,
		"2年",
	}

	err := robot.SendCard(NewCardMsgBuild(context.Background()).
		TitleColorGreen("Table 测试").
		AddElementMarkdown(fmt.Sprintf("**Merchant ID** %s", "M1232434")).
		AddElementMarkdown(fmt.Sprintf("**Merchant ID** %s", "M1232434")).
		AddElementTableFunc(
			[]*CardMsgElementTableTitle{
				{
					DisplayName: "客户名称",
					Width:       "",
					DataType:    "",
				},
				{
					DisplayName: "客户规模",
					Width:       "",
					DataType:    xconstant.FeiShuDataTypeOptions,
				},
				{
					DisplayName: "ARR(万元)",
					Width:       "",
					DataType:    "",
				},
				{
					DisplayName: "签约年限",
					Width:       "",
					DataType:    "",
				},
			}, func(add func(...interface{})) {
				for i := 1; i < 2; i++ {
					add(rows...)
				}
			}),
	)
	if err != nil {
		t.Error(err)
		return
	}

	time.Sleep(time.Second * time.Duration(3))
	t.Log("发送成功")
}

func TestFeiShuPerson(t *testing.T) {
	// "g96g63gf", "ec8a9g9g"
	client := NewRobotMsgClient("https://open.feishu.cn/open-apis/bot/v2/hook/9be60a3f-7fd9-44b9-8c56-ecefd1956f62")
	_ = client.SendCard(
		NewCardMsgBuild(context.Background()).
			Title("AT Test").
			AddPerson("g96g63gf", "ec8a9g9g"),
	)
	time.Sleep(3 * time.Second)
}
func TestFeiShuAT(t *testing.T) {
	// "g96g63gf", "ec8a9g9g"
	client := NewRobotMsgClient("https://open.feishu.cn/open-apis/bot/v2/hook/9be60a3f-7fd9-44b9-8c56-ecefd1956f62")
	_ = client.SendCard(
		NewCardMsgBuild(context.Background()).
			Title("AT Test").
			AddElementMarkdown(MarkdownAtWithUserId("g96g63gf", "ec8a9g9g", "qingqing098@gmail.com")),
	)
	time.Sleep(3 * time.Second)
}
func TestButtonAction(t *testing.T) {
	// "g96g63gf", "ec8a9g9g"
	client := NewRobotMsgClient("https://open.feishu.cn/open-apis/bot/v2/hook/9be60a3f-7fd9-44b9-8c56-ecefd1956f62")
	_ = client.SendCard(
		NewCardMsgBuild(context.Background()).
			Title("Button action Test").
			AddElementButtonsLayout("default", &ElementButtonBuild{
				buttons: []CardMsgElementActionButton{
					{
						Tag: "select_static",
						Placeholder: CardMsgElementActionButtonText{
							Tag:     "plain_text",
							Content: "请选择",
						},
						Options: []CardMsgElementActionButtonOption{
							{
								Text: CardMsgElementActionButtonText{
									Tag:     "plain_text",
									Content: "BD已知晓",
								},
								Value: "BDIKnow",
							},
							{
								Text: CardMsgElementActionButtonText{
									Tag:     "plain_text",
									Content: "商家已知晓",
								},
								Value: "MerchantIKnow",
							},
						},
						Value: map[string]any{
							"orderId": "1234567890",
						},
					},
				},
			}),
	)
	time.Sleep(3 * time.Second)

}
