package xconstant

import (
	"fmt"
	"testing"
	"time"
)

func Test_time(t *testing.T) {

	parse, err := time.Parse(TimeParseYMDHMS, "2022-06-02 15:04:05")

	_, _ = parse, err
	fmt.Println(1)
}
