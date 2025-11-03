package xelasticsearch

import (
	"context"
	"fmt"
	"github.com/elastic/go-elasticsearch/v7/esapi"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"testing"
)

func TestSetupElasticSearchFromConfigExtend(t *testing.T) {
	const check = false
	chk := check
	client := SetupElasticSearchFromConfigExtend(&xconfig.Bootstrap{
		Server: nil,
		Data: &xconfig.Data{
			Database: nil,
			Redis:    nil,
			Elasticsearch: &xconfig.Elasticsearch{
				URL:              "http://localhost:9200",
				Index:            "",
				Username:         "",
				Password:         "",
				CertAuthLocation: "",
				Shards:           0,
				Replicas:         0,
				Sniff:            &chk,
				Healthcheck:      &chk,
				Infolog:          "",
				Errorlog:         "",
				Tracelog:         "",
				EnableHttpClient: nil,
			},
		},
		PubSub:     nil,
		HttpClient: nil,
		DbMap:      nil,
		Fluent:     nil,
		TimeCost:   nil,
	})

	//client, err := elastic.NewClient(elastic.SetURL("http://localhost:9200"),
	//	elastic.SetSniff(false))
	//if err != nil {
	//	fmt.Println(err)
	//}
	do, err := client.DeleteIndex("ca-item-v1").Do(context.Background())
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(do)

}

func TestSetupElasticFromConfig(t *testing.T) {
	const check = false
	chk := check
	client := SetupElasticFromConfig(&xconfig.Bootstrap{
		Server: nil,
		Data: &xconfig.Data{
			Database:      nil,
			Redis:         nil,
			Elasticsearch: nil,
			Elastic: &xconfig.Elastic{
				CloudID:          "zw-search-test:YXAtc291dGhlYXN0LTEuYXdzLmZvdW5kLmlvOjQ0MyQzYmZlMmJkZWZlNDA0NjBlOWY2Zjk2OTY3MDBmZWU5ZCRkZDUwMWRlOTIzMWM0NzhmODkzOTYyZmU1ZjY5NmIwZA==",
				APIKey:           "MFdYUVNvTUJPUlc2VGY5UzMwVF86N1JmLVpKdEhRZEdqRC1VT3J2M1M5Zw==",
				ServiceToken:     "",
				URL:              "https://elastic:iwvNPorkPPyh9gV5tQHlGvB4@zw-search-test.es.ap-southeast-1.aws.found.io",
				Index:            "",
				Username:         "elastic",
				Password:         "iwvNPorkPPyh9gV5tQHlGvB4",
				CertAuthLocation: "",
				Shards:           0,
				Replicas:         0,
				Sniff:            &chk,
				Healthcheck:      &chk,
				Infolog:          "",
				Errorlog:         "",
				Tracelog:         "",
				EnableHttpClient: nil,
			},
		},
		PubSub:     nil,
		HttpClient: nil,
		DbMap:      nil,
		Fluent:     nil,
		TimeCost:   nil,
	})

	req := esapi.DeleteRequest{
		Index:               "ca-item-v1",
		DocumentType:        "",
		DocumentID:          "1",
		IfPrimaryTerm:       nil,
		IfSeqNo:             nil,
		Refresh:             "",
		Routing:             "",
		Timeout:             0,
		Version:             nil,
		VersionType:         "",
		WaitForActiveShards: "",
		Pretty:              false,
		Human:               false,
		ErrorTrace:          false,
		FilterPath:          nil,
		Header:              nil,
	}
	do, err := req.Do(context.Background(), client)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(do)

}
