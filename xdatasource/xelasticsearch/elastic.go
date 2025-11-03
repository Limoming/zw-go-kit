package xelasticsearch

import (
	"github.com/elastic/go-elasticsearch/v7"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
)

func SetupElasticFromConfig(bootStrap *xconfig.Bootstrap) *elasticsearch.Client {
	cfg := bootStrap.Data.Elastic
	c := elasticsearch.Config{
		Addresses:               []string{cfg.URL},
		Username:                cfg.Username,
		Password:                cfg.Password,
		CloudID:                 "",
		APIKey:                  cfg.APIKey,
		ServiceToken:            "",
		CertificateFingerprint:  "",
		Header:                  nil,
		CACert:                  nil,
		RetryOnStatus:           nil,
		DisableRetry:            false,
		EnableRetryOnTimeout:    false,
		MaxRetries:              0,
		CompressRequestBody:     false,
		DiscoverNodesOnStart:    false,
		DiscoverNodesInterval:   0,
		EnableMetrics:           false,
		EnableDebugLogger:       false,
		EnableCompatibilityMode: false,
		DisableMetaHeader:       false,
		UseResponseCheckOnly:    false,
		RetryBackoff:            nil,
		Transport:               nil,
		Logger:                  nil,
		Selector:                nil,
		ConnectionPoolFunc:      nil,
	}
	client, err := elasticsearch.NewClient(c)
	if err != nil {
		panic(err)
	}
	return client
}
