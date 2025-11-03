package xutil

import (
	"context"
	"fmt"
	"github.com/bmizerany/assert"
	"github.com/duke-git/lancet/v2/cryptor"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/infinitas-plus/zw-go-kit/xheader"
	"github.com/infinitas-plus/zw-go-kit/xid"
	"github.com/spf13/cast"
	"net/url"
	"testing"
)

func Test_Str(t *testing.T) {
	for _, i2 := range "0123456789" {
		fmt.Println(i2)
		fmt.Println(string(i2))
	}
}

func p2() {
	defer func() {
		_ = recover()
	}()
	panic("123")
}

func TestP(t *testing.T) {
	p2()
	fmt.Println("11111")
}

func Test_FullPhoneNumberInfo2(t *testing.T) {
	fmt.Println(FullPhoneNumberInfo2("+86-13800138000"))
	fmt.Println(FullPhoneNumberInfo2("+61-400000001"))
	fmt.Println(FullPhoneNumberInfo2("+65-93919995"))
	fmt.Println(FullPhoneNumberInfo2("+6096317698"))
	fmt.Println(FullPhoneNumberInfo2("+6096317698", true))
	fmt.Println(FullPhoneNumberInfo2("+60106000001"))
	fmt.Println(FullPhoneNumberInfo2("+8618980904721"))
	fmt.Println(FullPhoneNumberInfo2("+8608187880598"))
	fmt.Println(FullPhoneNumberInfo2("+8608187880598", true))
}
func Test_FullPhoneNumberInfo3(t *testing.T) {
	fmt.Println(FullPhoneNumberInfo2("+115086882355", true))
}

func Test_Group(t *testing.T) {

	x := make(map[string][]string, 0)

	x["xxx"] = append(x["xxx"], "111")
	x["xxx"] = append(x["xxx"], "111222")
	x["xxx"] = append(x["xxx"], "33333")
	fmt.Println(x)
}

func TestMaskNumber(t *testing.T) {
	mask := GetMaskPhoneNumber("0106000009")
	assert.Equal(t, "01****0009", mask)

	//mask2 := GetMaskPhoneNumber("0100")
	//fmt.Println(mask2)
	//assert.Equal(t, "01****0009", mask2)

}
func TestOssFilePath(t *testing.T) {
	ctx := context.Background()
	fmt.Println(OssFilePath(ctx, "https://d2saw1lbqo0rgb.cloudfront.net/s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp"))
	fmt.Println(OssFilePath(ctx, "s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp"))
	fmt.Println(OssFilePath(ctx, "https://d2saw1lbqo0rgb.cloudfront.net/s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp"))
	fmt.Println(OssFilePath(ctx, "s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp"))
}
func TestOssFilePath2(t *testing.T) {
	ctx := context.Background()
	u := OssImagePath(ctx, "https://d2saw1lbqo0rgb.cloudfront.net/s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp")
	fmt.Println(u)
	u2 := url.QueryEscape(u)
	fmt.Println(u2)
	fmt.Println(url.QueryUnescape(u2))
}

func TestOssFilePathRemoveDomain(t *testing.T) {
	// url := "http://macmini:4566/zw.file.testing/s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp"
	// url = "https://d2saw1lbqo0rgb.cloudfront.net/s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp"
	// url = "https://dgurozy8n0nle.cloudfront.net/s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp"
	// fmt.Println(OssFilePathRemoveDomain(url))
	fmt.Println(OssFilePathRemoveDomain("https://img.foodrushing.com/resize?u=https%3A%2F%2Fd2saw1lbqo0rgb.cloudfront.net%2Fs3_ac3c117711aa4ca8aaab3f07fcf9f229.webp"))
}

func TestId(t *testing.T) {
	fmt.Println(xid.NextObjectId(""))
}

func TestEn(t *testing.T) {
	url2 := "https://m.foodrushing.com/customer/favorites?headless=2&login=1"
	fmt.Println(url.PathEscape(url2))
	fmt.Println(url.QueryEscape(url2))
}

func TestMobile(t *testing.T) {
	ss := make([]string, 0, 4)
	ss = append(ss, "aa")
	fmt.Println(ss)
	xx, err := FullPhoneNumberInfo2("+16262132888")
	if err != nil {
		t.Error(err)
		return
	}
	fmt.Println(xx)
}

func TestMobile2222(t *testing.T) {
	ss := make([]string, 0, 4)
	ss = append(ss, "aa")
	fmt.Println(ss)
	xx, err := FullPhoneNumberInfo2("+601156911077")
	if err != nil {
		t.Error(err)
		return
	}
	fmt.Println(xx)
}
func TestMobile2(t *testing.T) {
	xx, err := FullPhoneNumberInfo("60", "01673992301")
	if err != nil {
		t.Error(err)
		return
	}

	fmt.Println(xx)
}

func TestResizeUrlEncrypt(t *testing.T) {
	ctx := context.Background()
	s := ResizeUrlEncrypt(ctx, "https://dgurozy8n0nle.cloudfront.net/s3_beef4ed2a4ad11eb8ee90228f2300138.png")
	fmt.Println(s)
	s2 := ResizeFullUrlDecrypt(s)
	fmt.Println(s2)
	s3 := ResizeUrlDecrypt("d2saw1lbqo0rgb.cloudfront.net/s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp")
	fmt.Println(s3)
	s4 := ResizeUrlDecrypt(resizeUrlAesPrefix + "d2saw1lbqo0rgb.cloudfront.net/s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp")
	fmt.Println(s4)
}

func TestResizeUrlEncrypt2(t *testing.T) {
	// install header extractor
	xheader.ExtractHeader = func(ctx context.Context, k string) string {
		if tr, ok := transport.FromServerContext(ctx); ok {
			return tr.RequestHeader().Get(k)
		}
		return ""
	}
	ctx := context.Background()
	s := OssImagePath(ctx, "https://dgurozy8n0nle.cloudfront.net/s3_beef4ed2a4ad11eb8ee90228f2300138.png", true)
	fmt.Println(s)
	s2 := ResizeFullUrlDecrypt(s)
	fmt.Println(s2)

	ss := OssImagePath(ctx, "s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp", true)
	fmt.Println(ss)
	ss2 := ResizeFullUrlDecrypt(ss)
	fmt.Println(ss2)
}

func TestResizeUrlEncrypt3(t *testing.T) {
	ctx := context.Background()
	defer timeCost("xx")()
	for i := 0; i < 200; i++ {
		s := OssImagePath(ctx, "https://d2saw1lbqo0rgb.cloudfront.net/s3_ac3c117711aa4ca8aaab3f07fcf9f229.webp"+cast.ToString(i), true)
		_ = s
	}
}

func TestResizeUrlEncrypt4(t *testing.T) {
	ctx := context.Background()
	s := ResizeUrlEncrypt(ctx, "https://dgurozy8n0nle.cloudfront.net/s3_beef4ed2a4ad11eb8esvg0228f2300138.SVG")
	fmt.Println(s)
	s2 := ResizeFullUrlDecrypt(s)
	fmt.Println(s2)
}

func TestEncrypt5(t *testing.T) {
	data := []byte("hello")
	key := []byte("abcdefghijklmnop")

	encrypted := cryptor.AesCbcEncrypt(data, key)
	decrypted := cryptor.AesCbcDecrypt(encrypted, key)

	fmt.Println(string(decrypted))
}
