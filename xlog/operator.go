package xlog

import (
	"context"
	"github.com/infinitas-plus/zw-go-kit/xconstant"
)

var operatorFunc func(ctx context.Context) xconstant.Operator

func InitOperatorContext(f func(ctx context.Context) xconstant.Operator) {
	operatorFunc = f
}

var _ xconstant.Operator = (*defaultOperatorStruct)(nil)

type defaultOperatorStruct struct {
}

func (d defaultOperatorStruct) GetOperatorId() string {
	return xconstant.OperatorTypeSystemOperatorId
}
func (d defaultOperatorStruct) GetOperatorName() string {
	return "系统"
}
func (d defaultOperatorStruct) GetOperatorType() xconstant.OperatorType {
	return xconstant.OperatorTypeSystem
}
func (d defaultOperatorStruct) GetOperatorFixMetadataKvs() map[string]string {
	return map[string]string{}
}

var defaultOperator = defaultOperatorStruct{}

func GetOperator(ctx context.Context) xconstant.Operator {
	if operatorFunc != nil {
		operator := operatorFunc(ctx)
		if operator != nil {
			return operator
		}
	}

	return defaultOperator
}
