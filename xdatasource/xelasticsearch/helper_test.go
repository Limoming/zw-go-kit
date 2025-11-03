package xelasticsearch

import (
	"fmt"
	"github.com/olivere/elastic/v7"
	"github.com/pkg/errors"
	"testing"
)

func TestIsNotFound(t *testing.T) {
	fmt.Println(elastic.IsNotFound(&elastic.Error{
		Status: 404,
	}))
	fmt.Println(IsNotFound(&elastic.Error{
		Status: 404,
	}))
	fmt.Println(elastic.IsNotFound(errors.WithStack(&elastic.Error{
		Status: 404,
	})))
	fmt.Println(IsNotFound(errors.WithStack(&elastic.Error{
		Status: 404,
	})))
}
