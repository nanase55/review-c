package data

import (
	"context"
	"fmt"
	pb "review-c/api/review/v1"
	"review-c/internal/biz"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type customerRepo struct {
	data *Data
	log  *log.Helper
}

func NewCustomerRepo(data *Data, logger log.Logger) biz.CustomerRepo {
	return &customerRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (c *customerRepo) CreateReview(ctx context.Context, param *biz.CreateReviewParam) (int64, error) {
	c.log.WithContext(ctx).Debugf("[data] CreateReview param:%v", param)

	// 1. 调用review-service rpc
	ret, err := c.data.rc.CreateReview(ctx, &pb.CreateReviewRequest{
		UserId:       param.UserId,
		OrderId:      param.OrderId,
		Score:        param.Score,
		ExpressScore: param.ExpressScore,
		ServiceScore: param.ServiceScore,
		Content:      param.Content,
		Anonymous:    param.Anonymous,
		PicInfo:      param.PicInfo,
		VideoInfo:    param.VideoInfo,
	})

	if err != nil {
		c.log.Errorf("[data] CreateReview 调用 review-service rpc CreateReview失败: %v", err)
		return 0, err
	}
	c.log.WithContext(ctx).Debugf("CreateReview return, ret:%v", ret)

	return ret.GetReviewId(), nil
}

func (c *customerRepo) ListReviewByUserID(ctx context.Context, userId string, lastId int64, size int32) (*pb.ListReviewByUserIdReply, error) {
	c.log.WithContext(ctx).Debugf("[data] ListReviewByUserID UserId: %d", userId)

	ret, err := c.data.rc.ListReviewByUserId(ctx, &pb.ListReviewByUserIdRequest{
		UserId: userId,
		LastId: lastId,
		Size:   int32(size),
	})
	if err != nil {
		c.log.Errorf("[data] ListReviewByUserID 调用 review-service rpc ListReviewByUserID失败: %v", err)
		return nil, err
	}

	return ret, nil
}

// LimitUserAction 使用Redis和Lua脚本对用户操作进行限流
func (c *customerRepo) LimitUserAction(ctx context.Context, userId string, windowMs int, limit int32) (bool, error) {
	luaScript := `
		-- KEYS[1] = 限流 key,比如 "limit:userId:123"
		-- ARGV[1] = 当前时间戳（毫秒）
		-- ARGV[2] = 窗口时间（毫秒）
		-- ARGV[3] = 最大请求数

		local now = tonumber(ARGV[1])       -- 当前时间戳（毫秒） Unix时间戳
		local window = tonumber(ARGV[2])    -- 滑动窗口大小（毫秒）
		local limit = tonumber(ARGV[3])     -- 最大允许请求数

		redis.call("ZREMRANGEBYSCORE", KEYS[1], 0, now - window)

		local count = redis.call("ZCARD", KEYS[1])

		if count >= limit then
			return 0 -- 超过最大请求数，被限流
		end

		redis.call("ZADD", KEYS[1], now, now)


		redis.call("EXPIRE", KEYS[1], math.ceil(window / 1000) + 1)

		return 1
		`

	key := "limit:userId:" + userId
	nowMs := time.Now().UnixNano() / int64(time.Millisecond) // 当前时间戳（毫秒）
	result, err := c.data.redis.Eval(ctx, luaScript, []string{key}, nowMs, windowMs, limit).Result()

	if err != nil {
		return false, err
	}

	val, ok := result.(int64)
	if !ok {
		return false, fmt.Errorf("redis.Eval 返回值 断言失败")
	}

	return val == 1, nil
}
