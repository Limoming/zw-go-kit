CURRENT_PATH = $(dir $(abspath $(lastword $(MAKEFILE_LIST))))
GOPATH:=$(shell go env GOPATH)
VERSION=$(shell git describe --tags --always)

# proto 操作
.PHONY: proto-common proto-app proto-admin proto-merchant-app proto-merchant-admin proto-private
proto-common:
	protoc --proto_path=. \
			--proto_path=./third_party \
    	   --go_out=paths=source_relative:. \
    	   $(shell find kit-protobuf -name *.proto)

upgrade-daily:
	# 号码验证库
	go get -u github.com/nyaruka/phonenumbers