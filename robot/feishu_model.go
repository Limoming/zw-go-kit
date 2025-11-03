package robot

import (
	"context"
	"fmt"
	"github.com/duke-git/lancet/v2/convertor"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/infinitas-plus/zw-go-kit/xlog"
	"github.com/infinitas-plus/zw-go-kit/xmeta"
	"github.com/infinitas-plus/zw-go-kit/xutil"
	"github.com/samber/lo"
	"strings"
)

type ButtonType string

type CardMsgConfig struct {
	EnableForward bool `json:"enable_forward"`
	UpdateMulti   bool `json:"update_multi"`
}

type CardMsgHeaderTitle struct {
	Tag     string `json:"tag"`
	Content string `json:"content"`
}

type CardMsgHeader struct {
	Title    CardMsgHeaderTitle `json:"title"`
	Template string             `json:"template"`
}

type CardMsgElementField struct {
	IsShort bool   `json:"is_short"`
	Text    string `json:"text"`
}

type CardMsgElement interface{}

type CardMsgElementDivText struct {
	Tag     string `json:"tag"`
	Content string `json:"content"`
}

type CardMsgElementDiv struct {
	Tag  string                `json:"tag"`
	Text CardMsgElementDivText `json:"text"`
}

type CardMsgElementMarkdown struct {
	Tag     string `json:"tag"`
	Content string `json:"content"`
}

type CardMsgElementNoteElements struct {
	Tag     string `json:"tag"`
	Content string `json:"content"`
}

type CardMsgElementNote struct {
	Tag      string                       `json:"tag"`
	Elements []CardMsgElementNoteElements `json:"elements"`
}

type CardMsgElementHr struct {
	Tag string `json:"tag"`
}

type CardMsgElementActionButtonText struct {
	Tag     string `json:"tag"`
	Content string `json:"content"`
}
type CardMsgElementActionButton struct {
	Tag         string                             `json:"tag"`
	Text        CardMsgElementActionButtonText     `json:"text,omitempty"`
	Placeholder CardMsgElementActionButtonText     `json:"placeholder,omitempty"`
	Url         string                             `json:"url,omitempty"`
	Type        string                             `json:"type,omitempty"`
	Options     []CardMsgElementActionButtonOption `json:"options,omitempty"`
	Value       map[string]any                     `json:"value,omitempty"`
}

type CardMsgElementActionButtonOption struct {
	Text       CardMsgElementActionButtonText `json:"text"`
	Value      string                         `json:"value"`
	ActionType string                         `json:"action_type,omitempty"`
}

type CardMsgElementAction struct {
	Tag     string                       `json:"tag"`
	Actions []CardMsgElementActionButton `json:"actions"`
	Layout  string                       `json:"layout"`
}

type CardMsgElementTableTitle struct {
	DisplayName string                   `json:"display_name"` // 列表名称
	Width       string                   `json:"width"`        // 宽度 取值范围是 [80px,600px] 的整数
	DataType    xconstant.FeiShuDataType `json:"data_type"`    // 列数据类型。可选值：text：不带格式的普通文本 options：选项标签 number：数字。默认在单元格中右对齐展示。若选择该数据类型，你可继续在 column 中添加 format 字段，设置数字的子格式属性
}

type TableDataTypeOption struct {
	Text  string `json:"text"`
	Color string `json:"color"`
}

type TableDataTypeOptionBuild struct {
	options []*TableDataTypeOption
}

func NewTableDataTypeOptionBuild() *TableDataTypeOptionBuild {
	return &TableDataTypeOptionBuild{
		options: make([]*TableDataTypeOption, 0),
	}
}

func (r *TableDataTypeOptionBuild) AddDataTypeOptionContent(title string, color string) *TableDataTypeOptionBuild {
	if color == "" {
		color = "default"
	}
	r.options = append(r.options, &TableDataTypeOption{
		Text:  title,
		Color: color,
	})
	return r
}
func (r *TableDataTypeOptionBuild) Build() []*TableDataTypeOption {
	return r.options
}

type CardMsgRequest struct {
	MsgType string  `json:"msg_type"`
	Card    CardMsg `json:"card"`
}
type CardMsg struct {
	Config   *CardMsgConfig   `json:"config"`
	Header   *CardMsgHeader   `json:"header"`
	Elements []CardMsgElement `json:"elements"`
}

func NewElementButtonBuild() *ElementButtonBuild {
	return &ElementButtonBuild{
		buttons: make([]CardMsgElementActionButton, 0, 10),
	}
}

type ElementButtonBuild struct {
	buttons []CardMsgElementActionButton
}

func MarkdownAtAll() string {
	return "<at id=all></at>"
}
func MarkdownAtWithUserId(feiShuUserId ...string) string {
	if len(feiShuUserId) == 0 {
		return ""
	}
	return strings.Join(lo.Map(feiShuUserId, func(userId string, _ int) string {
		return fmt.Sprintf("<at id=\"%s\"></at>", userId)
	}), "")
}

// AddElementButtonType 自定义按钮
func (r *ElementButtonBuild) AddElementButtonType(text string, url string, buttonType string) *ElementButtonBuild {
	r.buttons = append(r.buttons, CardMsgElementActionButton{
		Tag: "button",
		Text: CardMsgElementActionButtonText{
			Tag:     "plain_text",
			Content: text,
		},
		Url:  url,
		Type: buttonType,
	})
	return r
}

// AddElementButton 默认按钮
func (r *ElementButtonBuild) AddElementButton(text string, url string) *ElementButtonBuild {
	r.AddElementButtonType(text, url, "default")
	return r
}

// AddElementButtonPrimary 正常按钮
func (r *ElementButtonBuild) AddElementButtonPrimary(text string, url string) *ElementButtonBuild {
	r.AddElementButtonType(text, url, "primary")
	return r
}

// AddElementButtonDanger 警告按钮
func (r *ElementButtonBuild) AddElementButtonDanger(text string, url string) *ElementButtonBuild {
	r.AddElementButtonType(text, url, "danger")
	return r
}

func (r *ElementButtonBuild) AddElementButtonSelectStatic(optionValueMap map[string]string, valueMap map[string]any) *ElementButtonBuild {
	button := CardMsgElementActionButton{
		Tag: "select_static",
		Placeholder: CardMsgElementActionButtonText{
			Tag:     "plain_text",
			Content: "请选择",
		},
		Options: lo.MapToSlice(optionValueMap, func(key string, value string) CardMsgElementActionButtonOption {
			return CardMsgElementActionButtonOption{
				Text: CardMsgElementActionButtonText{
					Tag:     "plain_text",
					Content: value,
				},
				Value: key,
			}
		}),
		Value: valueMap,
	}
	r.buttons = append(r.buttons, button)
	return r
}

func (r *ElementButtonBuild) BuildButtons(buttons []CardMsgElementActionButton) *ElementButtonBuild {
	r.buttons = append(r.buttons, buttons...)
	return r
}

func (r *ElementButtonBuild) Build() []CardMsgElementActionButton {

	return r.buttons
}

func NewCardMsgBuild(ctx context.Context) *CardMsgBuild {
	clientFrom := ""
	traceId := ""
	clintInfo := ""
	if ctx != nil {
		traceId = xlog.TraceId(ctx)
		if xheader.ExtractHeader != nil {
			clientFrom = xheader.ExtractHeader(ctx, xheader.ClientFrom)
			appType := xmeta.AppType(ctx)
			if len(appType) > 0 {
				clintInfo = fmt.Sprintf("%s(%s)[%s] %s", appType, xmeta.AppVersion(ctx), xmeta.DeviceType(ctx), xmeta.DeviceId(ctx))
			}
		}
	}

	return &CardMsgBuild{
		elements:   make([]CardMsgElement, 0, 10),
		clientFrom: clientFrom,
		traceId:    traceId,
		clintInfo:  clintInfo,
	}
}

type CardMsgBuild struct {
	config     *CardMsgConfig
	header     *CardMsgHeader
	elements   []CardMsgElement
	clientFrom string
	traceId    string
	clintInfo  string
}

// Config 设置配置
func (r *CardMsgBuild) Config(enableForward bool, updateMulti bool) *CardMsgBuild {
	r.config = &CardMsgConfig{
		EnableForward: enableForward,
		UpdateMulti:   updateMulti,
	}
	return r
}

// Title 设置标题
func (r *CardMsgBuild) Title(title string) *CardMsgBuild {
	r.header = &CardMsgHeader{
		Title: CardMsgHeaderTitle{
			Tag:     "plain_text",
			Content: title,
		},
	}
	return r
}

// TitleColor 设置标题
func (r *CardMsgBuild) TitleColor(title string, color string) *CardMsgBuild {
	r.header = &CardMsgHeader{
		Title: CardMsgHeaderTitle{
			Tag:     "plain_text",
			Content: title,
		},
		Template: color,
	}
	return r
}

// TitleColorBlue 设置标题 Blue
func (r *CardMsgBuild) TitleColorBlue(title string) *CardMsgBuild {
	return r.TitleColor(title, "Blue")
}

// TitleColorGreen 设置标题 Green
func (r *CardMsgBuild) TitleColorGreen(title string) *CardMsgBuild {
	return r.TitleColor(title, "Green")
}

// TitleColorOrange 设置标题 Orange
func (r *CardMsgBuild) TitleColorOrange(title string) *CardMsgBuild {
	return r.TitleColor(title, "Orange")
}

// TitleColorRed 设置标题 Red
func (r *CardMsgBuild) TitleColorRed(title string) *CardMsgBuild {
	return r.TitleColor(title, "Red")
}

// TitleColorGrey 设置标题 Grey
func (r *CardMsgBuild) TitleColorGrey(title string) *CardMsgBuild {
	return r.TitleColor(title, "Grey")
}

// AddElementDivText Div Text
func (r *CardMsgBuild) AddElementDivText(text string) *CardMsgBuild {
	r.elements = append(r.elements, CardMsgElementDiv{
		Tag: "div",
		Text: CardMsgElementDivText{
			Tag:     "plain_text",
			Content: text,
		},
	})
	return r
}

func (r *CardMsgBuild) AddElementTable(columns []*CardMsgElementTableTitle, rows [][]interface{}) *CardMsgBuild {
	return r.AddElementTableFunc(columns, func(add func(...interface{})) {
		for _, row := range rows {
			add(row...)
		}
	})
}

func (r *CardMsgBuild) AddElementTableFunc(columns []*CardMsgElementTableTitle, rowsFunc func(add func(...interface{}))) *CardMsgBuild {
	columnLen := len(columns)
	rows := make([]map[string]interface{}, 0)
	rowsFunc(func(row ...interface{}) {
		rowValue := make(map[string]interface{}, columnLen)
		for i, v := range row {
			rowValue[fmt.Sprintf("K%d", i)] = v
		}
		rows = append(rows, rowValue)
	})
	if len(rows) == 0 {
		return r
	}

	tmpColumns := make([]map[string]interface{}, 0, columnLen)
	for index, column := range columns {
		reply, _ := convertor.StructToMap(*column)
		reply["name"] = fmt.Sprintf("K%d", index)
		if convertor.ToString(reply["data_type"]) == "\"\"" {
			reply["data_type"] = xconstant.FeiShuDataTypeText
		}
		if reply["width"] == "" {
			reply["width"] = "auto"
		}
		tmpColumns = append(tmpColumns, reply)
	}

	r.elements = append(r.elements, map[string]interface{}{
		"tag":       "table",
		"page_size": 10,
		"columns":   tmpColumns,
		"rows":      rows,
	})
	return r
}

// AddElementDivMd Div Markdown | Markdown不完整支持，支持内容看链接 https://open.feishu.cn/document/ukTMukTMukTM/uADOwUjLwgDM14CM4ATN
func (r *CardMsgBuild) AddElementDivMd(markdown string) *CardMsgBuild {
	r.elements = append(r.elements, CardMsgElementDiv{
		Tag: "div",
		Text: CardMsgElementDivText{
			Tag:     "lark_md",
			Content: markdown,
		},
	})
	return r
}

func (r *CardMsgBuild) AddPerson(userId ...string) *CardMsgBuild {
	r.elements = append(r.elements, map[string]any{
		"tag":         "person_list",
		"size":        "small",
		"show_avatar": true,
		"show_name":   true,
		"style":       "capsule",
		"persons": xutil.When(len(userId) > 0, func() []map[string]string {
			return lo.Map(userId, func(uid string, _ int) map[string]string {
				return map[string]string{
					"id": uid,
				}
			})
		}),
	})

	return r
}

// AddElementMarkdown Markdown | Markdown不完整支持，支持内容看链接  https://open.feishu.cn/document/ukTMukTMukTM/uADOwUjLwgDM14CM4ATN
func (r *CardMsgBuild) AddElementMarkdown(markdown string) *CardMsgBuild {
	r.elements = append(r.elements, CardMsgElementMarkdown{
		Tag:     "markdown",
		Content: markdown,
	})
	return r
}

// AddElementHr 分割线
func (r *CardMsgBuild) AddElementHr() *CardMsgBuild {
	r.elements = append(r.elements, CardMsgElementHr{Tag: "hr"})
	return r
}

// AddElementButton 单个按钮
func (r *CardMsgBuild) AddElementButton(text string, url string) *CardMsgBuild {
	r.elements = append(r.elements, CardMsgElementAction{
		Tag: "action",
		Actions: []CardMsgElementActionButton{
			{
				Tag: "button",
				Text: CardMsgElementActionButtonText{
					Tag:     "plain_text",
					Content: text,
				},
				Url: url,
			},
		},
	})
	return r
}

// AddElementButtons 使用 NewElementButtonBuild 增加批量按钮  默认布局
func (r *CardMsgBuild) AddElementButtons(buttonBuild *ElementButtonBuild) *CardMsgBuild {
	r.elements = append(r.elements, CardMsgElementAction{
		Tag:     "action",
		Actions: buttonBuild.Build(),
	})
	return r
}

// AddElementButtonsLayout 使用 NewElementButtonBuild 增加批量按钮  自定义布局
func (r *CardMsgBuild) AddElementButtonsLayout(layout string, buttonBuild *ElementButtonBuild) *CardMsgBuild {
	r.elements = append(r.elements, CardMsgElementAction{
		Tag:     "action",
		Actions: buttonBuild.Build(),
		Layout:  layout,
	})
	return r
}

// AddElementButtonsLayoutBisected 使用 NewElementButtonBuild 增加批量按钮 使用 bisected 为二等分布局，每行两列交互元素
func (r *CardMsgBuild) AddElementButtonsLayoutBisected(buttonBuild *ElementButtonBuild) *CardMsgBuild {
	r.AddElementButtonsLayout("bisected", buttonBuild)
	return r
}

// AddElementButtonsLayoutTrisection 使用 NewElementButtonBuild 增加批量按钮 使用 trisection 为三等分布局，每行三列交互元素
func (r *CardMsgBuild) AddElementButtonsLayoutTrisection(buttonBuild *ElementButtonBuild) *CardMsgBuild {
	r.AddElementButtonsLayout("trisection", buttonBuild)
	return r
}

// AddElementButtonsLayoutFlow  使用 NewElementButtonBuild 增加批量按钮 使用 flow 为流式布局元素会按自身大小横向排列并在空间不够的时候折行
func (r *CardMsgBuild) AddElementButtonsLayoutFlow(buttonBuild *ElementButtonBuild) *CardMsgBuild {
	r.AddElementButtonsLayout("flow", buttonBuild)
	return r
}

// AddNote  次要信息
func (r *CardMsgBuild) AddNote(note string) *CardMsgBuild {
	r.elements = append(r.elements, CardMsgElementNote{
		Tag: "note",
		Elements: []CardMsgElementNoteElements{
			{
				Tag:     "plain_text",
				Content: note,
			},
		},
	})
	return r
}

func (r *CardMsgBuild) Build() CardMsgRequest {
	return r.build("")
}

func (r *CardMsgBuild) build(titleSendMsgPrefix string) CardMsgRequest {
	header := r.header
	if len(titleSendMsgPrefix) > 0 {
		if header == nil {
			r.Title(titleSendMsgPrefix)
			header = r.header
		} else {
			header.Title.Content = fmt.Sprintf("%s%s", titleSendMsgPrefix, header.Title.Content)
		}
	}

	if len(r.clientFrom) > 0 {
		r.AddNote(fmt.Sprintf("clientFrom: %s", r.clientFrom))
	}
	if len(r.traceId) > 0 {
		r.AddNote(fmt.Sprintf("traceId: %s", r.traceId))
	}
	if len(r.clintInfo) > 0 {
		r.AddNote(r.clintInfo)
	}
	return CardMsgRequest{
		MsgType: "interactive",
		Card: CardMsg{
			Config:   r.config,
			Header:   header,
			Elements: r.elements,
		},
	}
}
