package xmq

import (
	"context"
	"fmt"
	"github.com/infinitas-plus/zw-go-kit/robot"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/infinitas-plus/zw-go-kit/xerror"
	"github.com/infinitas-plus/zw-go-kit/xmq/pubsub"
	"github.com/infinitas-plus/zw-go-kit/xroutines"
)

func redeliveryRobot(ctx context.Context, topic string, msg pubsub.Msg, seconds uint32, err error) {
	defer xroutines.Recover()
	if xenv.Local() {
		return
	}

	_ = robot.Robot.SendCard(robot.NewCardMsgBuild(ctx).
		TitleColorOrange(fmt.Sprintf("MQ重复投递[%ds](%d)", seconds, msg.RedeliveryCount())).
		AddElementMarkdown(fmt.Sprintf("**topic:** %s", topic)).
		AddElementMarkdown(fmt.Sprintf("**msgId:** %s", msg.MsgId())).
		AddElementMarkdown(fmt.Sprintf("**key:** %s", msg.Key())).
		AddElementMarkdown(fmt.Sprintf("**payload:** %s", string(msg.Payload()))).
		AddElementHr().
		AddNote(xerror.ErrorStackMsg("", err, "")))
}
func redeliveryRobotEnd(ctx context.Context, topic string, msg pubsub.Msg, seconds uint32, err error) {
	defer xroutines.Recover()
	if xenv.Local() {
		return
	}

	_ = robot.Robot.SendCard(robot.NewCardMsgBuild(ctx).
		TitleColorRed(fmt.Sprintf("MQ重复投递达到最大次数[%ds](%d)", seconds, msg.RedeliveryCount())).
		AddElementMarkdown(fmt.Sprintf("**topic:** %s", topic)).
		AddElementMarkdown(fmt.Sprintf("**msgId:** %s", msg.MsgId())).
		AddElementMarkdown(fmt.Sprintf("**key:** %s", msg.Key())).
		AddElementMarkdown(fmt.Sprintf("**payload:** %s", string(msg.Payload()))).
		AddElementHr().
		AddNote(xerror.ErrorStackMsg("", err, "")))
}
func slowRobot(ctx context.Context, topic string, msg pubsub.Msg, seconds uint32, err error) {
	defer xroutines.Recover()
	if xenv.Local() {
		return
	}

	b := robot.NewCardMsgBuild(ctx)
	if err != nil {
		b = b.TitleColorRed(fmt.Sprintf("MQ执行太慢啦(%ds)", seconds))
	} else {
		b = b.TitleColorOrange(fmt.Sprintf("MQ执行太慢啦(%ds)", seconds))
	}
	b = b.AddElementMarkdown(fmt.Sprintf("**topic:** %s", topic)).
		AddElementMarkdown(fmt.Sprintf("**msgId:** %s", msg.MsgId())).
		AddElementMarkdown(fmt.Sprintf("**key:** %s", msg.Key())).
		AddElementMarkdown(fmt.Sprintf("**payload:** %s", string(msg.Payload()))).
		AddElementHr().
		AddNote(fmt.Sprintf("请及时检查,如果业务正常请合理设置slowSeconds%s", xerror.ErrorStackMsg("", err, "")))
	_ = robot.Robot.SendCard(b)
}

func hasCloseTaskRobot(msg string) {
	defer xroutines.Recover()
	if xenv.Local() {
		return
	}

	_ = robot.Robot.SendCard(robot.NewCardMsgBuild(context.Background()).
		TitleColorRed("MQ状态不正常").
		AddNote(msg))
}
func mqSendNotProducer(ctx context.Context, topic string) {
	defer xroutines.Recover()
	if xenv.Local() {
		return
	}

	_ = robot.Robot.SendCard(robot.NewCardMsgBuild(ctx).
		TitleColorRed("MQ发送消息异常[没有Producer]").
		AddElementMarkdown(fmt.Sprintf("**topic:** %s", topic)).
		AddElementHr().
		AddNote("请检查是否在Pub内注册该Topic"))
}

func mqSendError(ctx context.Context, topic string, elapsed int, err error) {
	defer xroutines.Recover()
	if xenv.Local() {
		return
	}

	_ = robot.Robot.SendCard(robot.NewCardMsgBuild(ctx).
		TitleColorRed(fmt.Sprintf("MQ发送消息异常[%d]", elapsed)).
		AddElementMarkdown(fmt.Sprintf("**topic:** %s", topic)).
		AddElementHr().
		AddNote(xerror.ErrorStackMsg("", err, "")))
}
