package xerror

import (
	"fmt"
	"github.com/go-kratos/kratos/v2/errors"
	werrors "github.com/pkg/errors"
	"runtime"
	"testing"
)

// GenericOpenAPIError Provides access to the body, error and model on returned errors.
type GenericOpenAPIError struct {
	body  []byte
	error string
	model interface{}
}

// Error returns non-empty string if there was an error.
func (e GenericOpenAPIError) Error() string {
	return e.error
}

// Body returns the raw bytes of the response
func (e GenericOpenAPIError) Body() []byte {
	return e.body
}

// Model returns the unpacked model of the error
func (e GenericOpenAPIError) Model() interface{} {
	return e.model
}

func Test_Unwrap(t *testing.T) {
	err := werrors.New("xxx")
	errArr := Unwrap(err)

	err2 := werrors.WithStack(errors.NotFound(NotFound, "xxx").WithCause(err))
	errArr2 := Unwrap(err2)
	fmt.Println(len(errArr), len(errArr2))
}

func TestGenericOpenAPIError(t *testing.T) {
	e := GenericOpenAPIError{
		body:  []byte("{\"code\":400,\"reason\":\"WRONG_ORDER_STATUS\",\"message\":\"错误的订单状态\",\"metadata\":{}}"),
		error: "400 Bad Request",
	}

	err := FromOpenApiError(&e)
	if err != nil {
		println(err)
	}
}

func TestFromError(t *testing.T) {
	err := werrors.WithStack(errors.NotFound(NotFound, "xxx"))
	err2 := errors.FromError(err)

	fmt.Println("err:", err2)

}

func TestXXSX(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	fmt.Println(file)
}

func TestPrintStackInfo(t *testing.T) {
	fmt.Println(PrintStackInfo())
}
