package xlog

import "fmt"

func NewLogMetadata() LogMetadata {
	return &logMetadataImpl{
		data: make(map[string]string),
	}
}

func NewLogMetadataBiz() LogMetadataBiz {
	return &logMetadataBizImpl{}
}

type LogMetadata interface {
	BizType(bizType string) LogMetadata
	SubBizType(subBizType string) LogMetadata
	BizKey(bizKey string) LogMetadata
	Put(key string, value interface{}) LogMetadata
	PutMap(data map[string]string) LogMetadata
	Msg(format string, a ...interface{}) LogMetadata
	Req(a interface{}) LogMetadata
	Reqs(a ...interface{}) LogMetadata
	Resp(a interface{}) LogMetadata
	Resps(a ...interface{}) LogMetadata
	Error(err error) LogMetadata
	Build() map[string]string
}
type logMetadataImpl struct {
	data map[string]string
}

func (l *logMetadataImpl) Req(a interface{}) LogMetadata {
	l.data["req"] = toJsonStr(a)
	return l
}
func (l *logMetadataImpl) Reqs(a ...interface{}) LogMetadata {
	l.data["reqs"] = toJsonStr(a)
	return l
}

func (l *logMetadataImpl) Resp(a interface{}) LogMetadata {
	l.data["resp"] = toJsonStr(a)
	return l
}
func (l *logMetadataImpl) Resps(a ...interface{}) LogMetadata {
	l.data["resps"] = toJsonStr(a)
	return l
}

func (l *logMetadataImpl) BizType(bizType string) LogMetadata {
	l.data["bizType"] = bizType
	return l
}
func (l *logMetadataImpl) SubBizType(subBizType string) LogMetadata {
	l.data["subBizType"] = subBizType
	return l
}

func (l *logMetadataImpl) BizKey(bizKey string) LogMetadata {
	l.data["bizKey"] = bizKey
	return l
}

func (l *logMetadataImpl) Put(key string, value interface{}) LogMetadata {
	l.data[key] = toJsonStr(value)
	return l
}
func (l *logMetadataImpl) PutMap(data map[string]string) LogMetadata {
	for k, v := range data {
		l.data[k] = v
	}
	return l
}
func (l *logMetadataImpl) Msg(format string, a ...interface{}) LogMetadata {
	l.data["msg"] = fmt.Sprintf(format, a...)
	return l
}
func (l *logMetadataImpl) Error(err error) LogMetadata {
	l.data["error"] = fmt.Sprintf("%+v", err)
	return l
}

func (l *logMetadataImpl) Build() map[string]string {
	return l.data
}

type LogMetadataBiz interface {
	BizType(bizType string) LogMetadataBiz
	SubBizType(subBizType string) LogMetadataBiz
	BizKey(bizKey string) LogMetadataBiz
	BizParam(bizParam map[string]string) LogMetadataBiz
	Build(metadata map[string]string) map[string]string
	NewMetadata() LogMetadata
}

type logMetadataBizImpl struct {
	bizType    string
	subBizType string
	bizKey     string
	bizParam   map[string]string
}

func (l *logMetadataBizImpl) BizType(bizType string) LogMetadataBiz {
	l.bizType = bizType
	return l
}
func (l *logMetadataBizImpl) SubBizType(subBizType string) LogMetadataBiz {
	l.subBizType = subBizType
	return l
}

func (l *logMetadataBizImpl) BizKey(bizKey string) LogMetadataBiz {
	l.bizKey = bizKey
	return l
}

func (l *logMetadataBizImpl) BizParam(bizParam map[string]string) LogMetadataBiz {
	l.bizParam = bizParam
	return l
}

func (l *logMetadataBizImpl) Build(metadata map[string]string) map[string]string {
	return MergeMetadata(map[string]string{
		"bizType":    l.bizType,
		"subBizType": l.subBizType,
		"bizKey":     l.bizKey,
	}, l.bizParam, metadata)
}
func (l *logMetadataBizImpl) NewMetadata() LogMetadata {
	return &logMetadataImpl{
		data: l.Build(map[string]string{}),
	}
}
