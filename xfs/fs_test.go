package xfs

import (
	"os"
	"testing"
)

func TestInitCustomFs(t *testing.T) {
	fs, err := InitAndReplace("/Users/puzhengsong/Desktop/zw/zw-iris/examples/skeleton", "skeleton", "demo")
	if err != nil {
		panic(err)
	}
	err = fs.Create("demo")
	if err != nil {
		panic(err)
	}
}

func TestInitAndReplaceV2(t *testing.T) {
	fs, err := InitAndReplaceV2("/Users/puzhengsong/Desktop/java/springboot-skeleton", "springboot-skeleton", "pzs", "product", "demo")
	if err != nil {
		panic(err)
	}
	err = fs.Create("demo")
	if err != nil {
		panic(err)
	}
}

func TestA(t *testing.T) {
	err := os.MkdirAll("demo/cmd", 0777)
	if err != nil {
		panic(err)
	}
}
