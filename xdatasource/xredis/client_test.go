package xredis

import (
	"context"
	"github.com/go-redis/redis/v8"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	//c, _ := NewClient(&xconfig.Redis{
	//	Addr: "127.0.0.1:6379",
	//	Db:   0,
	//})
	//if c == nil {
	//	panic("nil")
	//}
	//
	//write, err := c.Write()
	//if err != nil {
	//	panic(err)
	//}
	//cmd := write.Ping(context.Background())
	//if cmd.Err() != nil {
	//	panic(cmd.Err())
	//}
}

func TestNewRedisServerClient(t *testing.T) {
	rdb := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    "mymaster",
		SentinelAddrs: []string{":26379"},
		//Password:         "wtWhZwhWHX",
		SentinelPassword: "wtWhZwhWHX",
	})
	println(rdb)

	get := rdb.Get(context.Background(), "key1")
	println(get.Err().Error())
}

func TestNewClusterClient(t *testing.T) {
	rdb := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs: []string{":26379"},

		// To route commands by latency or randomly, enable one of the following.
		//RouteByLatency: true,
		//RouteRandomly: true,
		Username: "default",
		Password: "SwzJ6VKUM9",
	})
	get := rdb.Get(context.Background(), "key1")
	println(get.Err().Error())
}

func TestNewClient2(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     ":6379",
		Username: "default",
		Password: "SwzJ6VKUM9",
		DB:       0,
	})
	get := rdb.Get(context.Background(), "key1")
	println(get.Err().Error())
}

func TestNewMasterSlaveSimpe(t *testing.T) {
	master := redis.NewClient(&redis.Options{
		Addr:     ":6379",
		Username: "default",
		Password: "nXfUkR4GLZ",
		DB:       0,
	})
	read := redis.NewClient(&redis.Options{
		Addr:     ":36379",
		Username: "default",
		Password: "nXfUkR4GLZ",
		DB:       0,
	})

	cmd := master.Set(context.Background(), "hello", "world", 120*time.Second)
	s, err := cmd.Result()
	if err != nil {
		println(cmd.Err().Error())
	} else {
		println(s)
	}

	getCmd := read.Get(context.Background(), "hello")
	result, err := getCmd.Result()
	if err != nil {
		println(getCmd.Err().Error())
	} else {
		println(result)
	}

	wrongCmd := read.Set(context.Background(), "wrongput", "wrongvalue", 120*time.Second)
	w, err := wrongCmd.Result()
	if err != nil {
		println(wrongCmd.Err().Error())
	} else {
		println(w)
	}
}

func TestClientWithHost(t *testing.T) {
	read := redis.NewClient(&redis.Options{
		//Addr:     "kubernetes.docker.internal:6379",
		Addr:     ":6379",
		Username: "default",
		Password: "EXcwbBj3TA",
		DB:       0,
	})
	getCmd := read.Get(context.Background(), "hello")
	result, err := getCmd.Result()
	if err != nil {
		println(getCmd.Err().Error())
	} else {
		println(result)
	}
}
