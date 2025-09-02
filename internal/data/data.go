package data

import (
	"context"
	v1 "review-c/api/review/v1"
	"review-c/internal/conf"

	"github.com/go-kratos/kratos/contrib/registry/consul/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/google/wire"
	"github.com/hashicorp/consul/api"
	"github.com/redis/go-redis/v9"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewCustomerRepo, NewReviewServiceClient, NewDiscovery)

// Data .
type Data struct {
	// TODO wrapped database client
	rc    v1.ReviewClient
	log   *log.Helper
	redis *redis.Client
}

// NewData .
func NewData(c *conf.Data, rc v1.ReviewClient, logger log.Logger) (*Data, func(), error) {
	redisClient := redis.NewClient(&redis.Options{
		Addr: c.Redis.Addr,
	})
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
		redisClient.Close()
	}
	return &Data{
		rc:    rc,
		log:   log.NewHelper(logger),
		redis: redisClient,
	}, cleanup, nil
}

// NewReviewServiceClient 创建一个连接 review-service 的GRPC Client端
func NewReviewServiceClient(d registry.Discovery) v1.ReviewClient {
	// import "github.com/go-kratos/kratos/v2/transport/grpc"
	conn, err := grpc.DialInsecure(
		context.Background(),
		grpc.WithEndpoint("discovery:///review.service"), // kratos固定写法 + consul注册名
		grpc.WithDiscovery(d),                            // 发现器
		grpc.WithMiddleware(
			recovery.Recovery(),
			validate.Validator(),
		),
	)
	if err != nil {
		panic(err)
	}
	return v1.NewReviewClient(conn)
}

func NewDiscovery(conf *conf.Registry) registry.Discovery {
	// new consul client
	c := api.DefaultConfig()
	c.Address = conf.Consul.Address // 使用配置文件中的值
	c.Scheme = conf.Consul.Scheme

	client, err := api.NewClient(c)
	if err != nil {
		panic(err)
	}
	// new reg with consul client
	reg := consul.New(client, consul.WithHealthCheck(true))
	return reg
}
