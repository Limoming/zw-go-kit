package xlog

import (
	"github.com/emirpasic/gods/sets/hashset"
	"github.com/infinitas-plus/zw-go-kit/kit-protobuf/common"
	"github.com/infinitas-plus/zw-go-kit/xcast"
)

var allLogFunctionKey = hashset.New()
var AllLogFunction []*LogFunction

var allLogTypeKey = hashset.New()
var AllLogType []*LogType

func ListLogFunctionByTags(tags ...string) []*LogFunction {
	if len(tags) == 0 {
		return []*LogFunction{}
	}
	ts := hashset.New(xcast.StrSliceToSlice(tags)...)
	var retLogFunction []*LogFunction
	for _, f := range AllLogFunction {
		hasTag := false
		for _, tag := range f.tags {
			if ts.Size() > 0 && ts.Contains(tag) {
				hasTag = true
				break
			}
		}
		if hasTag {
			retLogFunction = append(retLogFunction, f)
		}
	}
	return retLogFunction
}

func IamLog(applicationId string) *common.IamApplicationLogReply {
	allLogFunctionMap := make(map[string]*common.IamApplicationLog, len(AllLogFunction))
	for _, f := range AllLogFunction {
		allLogFunctionMap[f.id] = &common.IamApplicationLog{
			TypeId:   f.id,
			Name:     f.name,
			Children: []*common.IamApplicationLog{},
		}
	}

	groups := make([]*common.IamApplicationLog, 0, len(AllLogFunction))
	var hasGroups = hashset.New()
	for _, lt := range AllLogType {
		fid := lt.FuncId()
		if f, ok := allLogFunctionMap[fid]; ok {
			if hasGroups.Size() == 0 || !hasGroups.Contains(fid) {
				groups = append(groups, f)
				hasGroups.Add(fid)
			}
			f.Children = append(f.Children, &common.IamApplicationLog{
				TypeId:   lt.Id(),
				Name:     lt.Name(),
				Children: nil,
			})
		}
	}

	return &common.IamApplicationLogReply{
		ApplicationId: applicationId,
		Groups:        groups,
	}
}

type LogFunction struct {
	id   string
	name string
	tags []string
}

func (l *LogFunction) Id() string {
	return l.id
}
func (l *LogFunction) Name() string {
	return l.name
}
func (l *LogFunction) Tags() []string {
	return l.tags
}

func (l *LogFunction) ContainsTag(tag string) bool {
	for _, s := range l.tags {
		if s == tag {
			return true
		}
	}
	return false
}
func NewLogFunction(id string, name string, tags []string) *LogFunction {
	l := &LogFunction{
		id:   id,
		name: name,
		tags: tags,
	}
	if allLogFunctionKey.Size() == 0 || !allLogFunctionKey.Contains(id) {
		allLogFunctionKey.Add(id)
		AllLogFunction = append(AllLogFunction, l)
	}
	return l
}

type LogType struct {
	logFunction *LogFunction
	id          string
	name        string
}

func (l *LogType) FuncId() string {
	return l.logFunction.id
}
func (l *LogType) Id() string {
	return l.id
}
func (l *LogType) Name() string {
	return l.name
}

func NewLogType(logFunction *LogFunction, id string, name string) *LogType {
	l := &LogType{
		logFunction: logFunction,
		id:          id,
		name:        name,
	}
	if allLogTypeKey.Size() == 0 || !allLogTypeKey.Contains(id) {
		allLogTypeKey.Add(id)
		AllLogType = append(AllLogType, l)
	}
	return l
}
