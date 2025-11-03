package xpdf

import (
	"context"
	"fmt"
	client "github.com/infinitas-plus/zw-go-kit/xclient"
	"testing"
	"time"
)

func TestApi2Pdf_Gen(t *testing.T) {
	html := `<table width="100%" border="0" cellpadding="0" cellspacing="0">
abc123
</table>`
	c := client.NewRestClient("https", "v2018.api2pdf.com", 443, client.EmptyError)
	pdf := NewPdf(c)
	timeout, cancelFunc := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancelFunc()
	gen, err := pdf.Gen(timeout, &html)
	fmt.Println(gen, err)
}
