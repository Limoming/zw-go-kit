package xconstant

import (
	"fmt"
	"testing"
	"time"
)

func TestTime(t *testing.T) {

	x := time.Unix(0, 0)
	fmt.Println(x == DefaultTime)
	fmt.Println(DefaultTime.Equal(x))
	fmt.Println(x.UTC() == DefaultTime)

}
