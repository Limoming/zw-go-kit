package xelasticsearch

import (
	"crypto/tls"
	"crypto/x509"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/olivere/elastic/v7"
	"github.com/olivere/elastic/v7/config"
	"github.com/pkg/errors"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strings"
)

func SetupElasticSearchDefault() *elastic.Client {
	client, err := elastic.NewClient()
	if err != nil {
		panic(err)
	}
	return client
}

func SetupElasticSearchFromConfig(bootStrap *xconfig.Bootstrap) *elastic.Client {
	cfg := bootStrap.Data.Elasticsearch
	c := config.Config{
		URL:         cfg.URL,
		Index:       cfg.Index,
		Username:    cfg.Username,
		Password:    cfg.Password,
		Shards:      cfg.Shards,
		Replicas:    cfg.Replicas,
		Sniff:       cfg.Sniff,
		Healthcheck: cfg.Healthcheck,
		Infolog:     cfg.Infolog,
		Errorlog:    cfg.Infolog,
		Tracelog:    cfg.Infolog,
	}
	client, err := elastic.NewClientFromConfig(&c)
	if err != nil {
		panic(err)
	}
	return client
}

func SetupElasticSearchFromConfigExtend(bootStrap *xconfig.Bootstrap) *elastic.Client {
	cfg := bootStrap.Data.Elasticsearch
	c := config.Config{
		URL:         cfg.URL,
		Index:       cfg.Index,
		Username:    cfg.Username,
		Password:    cfg.Password,
		Shards:      cfg.Shards,
		Replicas:    cfg.Replicas,
		Sniff:       cfg.Sniff,
		Healthcheck: cfg.Healthcheck,
		Infolog:     cfg.Infolog,
		Errorlog:    cfg.Infolog,
		Tracelog:    cfg.Infolog,
	}
	options, err := configToOptions(&c)
	if err != nil {
		panic(err)
	}
	httpClientOption := getHttpClientOption(cfg)
	if options != nil && httpClientOption != nil {
		options = append(options, httpClientOption)
	}
	client, err := elastic.NewClient(options...)
	if err != nil {
		panic(err)
	}
	return client
}

func getHttpClientOption(cfg *xconfig.Elasticsearch) elastic.ClientOptionFunc {
	if cfg == nil {
		return nil
	}

	// 不要配置 http
	if cfg.EnableHttpClient != nil && !*cfg.EnableHttpClient {
		return nil
	}

	if cfg.CertAuthLocation != "" {
		location := cfg.CertAuthLocation
		if !strings.HasSuffix(location, "/") {
			location = location + "/"
		}
		tlsCertLocation := location + "tls.crt"
		tlsKeyLocation := location + "tls.crt"
		cert, err := tls.LoadX509KeyPair(tlsCertLocation, tlsKeyLocation)
		log.Printf("==============certlocation:%s,%s=============", tlsCertLocation, tlsKeyLocation)
		if err != nil {
			log.Printf("read tlsCert file error! %s", err.Error())
		}
		caCertLocation := location + "ca.crt"
		caCert, err := ioutil.ReadFile(caCertLocation)
		if err != nil {
			log.Printf("read caCert file error! %s", err.Error())
		}
		caCertPool := x509.NewCertPool()
		caCertPool.AppendCertsFromPEM(caCert)

		// Setup HTTPS client
		tlsConfig := &tls.Config{
			RootCAs:            caCertPool,
			Certificates:       []tls.Certificate{cert},
			InsecureSkipVerify: true, //nolint:gosec
		}
		transport := &http.Transport{
			TLSClientConfig: tlsConfig,
			//TLSHandshakeTimeout: 5 * time.Second,
		}

		httpClient := &http.Client{
			Transport: transport,
			//Timeout:   time.Second * 10,
		}
		return elastic.SetHttpClient(httpClient)
	} else {
		log.Println("==========cert location is empty,skip cert check!==========")
		//跳过证书验证
		transport := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec
		}

		httpClient := &http.Client{
			Transport: transport,
			//Timeout:   time.Second * 10,
		}
		return elastic.SetHttpClient(httpClient)
	}

}

//来自olivere的源码
func configToOptions(cfg *config.Config) ([]elastic.ClientOptionFunc, error) {
	var options []elastic.ClientOptionFunc
	if cfg != nil {
		if cfg.URL != "" {
			options = append(options, elastic.SetURL(cfg.URL))
		}
		if cfg.Errorlog != "" {
			f, err := os.OpenFile(cfg.Errorlog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return nil, errors.Wrap(err, "unable to initialize error log")
			}
			l := log.New(f, "", 0)
			options = append(options, elastic.SetErrorLog(l))
		}
		if cfg.Tracelog != "" {
			f, err := os.OpenFile(cfg.Tracelog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return nil, errors.Wrap(err, "unable to initialize trace log")
			}
			l := log.New(f, "", 0)
			options = append(options, elastic.SetTraceLog(l))
		}
		if cfg.Infolog != "" {
			f, err := os.OpenFile(cfg.Infolog, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				return nil, errors.Wrap(err, "unable to initialize info log")
			}
			l := log.New(f, "", 0)
			options = append(options, elastic.SetInfoLog(l))
		}
		if cfg.Username != "" || cfg.Password != "" {
			options = append(options, elastic.SetBasicAuth(cfg.Username, cfg.Password))
		}
		if cfg.Sniff != nil {
			options = append(options, elastic.SetSniff(*cfg.Sniff))
		}
		if cfg.Healthcheck != nil {
			options = append(options, elastic.SetHealthcheck(*cfg.Healthcheck))
		}
	}
	return options, nil
}
