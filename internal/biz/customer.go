package biz

import (
	"context"
	v1 "review-c/api/customer/v1"

	"github.com/go-kratos/kratos/v2/log"
)

type CreateReviewParam struct {
	UserId       int64
	OrderId      int64
	Score        int32
	ServiceScore int32
	ExpressScore int32
	Content      string
	Anonymous    bool
}

type CustomerRepo interface {
	CreateReview(context.Context, *CreateReviewParam) (int64, error)

	LimitUserAction(ctx context.Context, userId int, windowMs int, limit int) (bool, error)
}

type CustomerUsecase struct {
	repo CustomerRepo
	log  *log.Helper
}

func NewCustomerUsecase(repo CustomerRepo, logger log.Logger) *CustomerUsecase {
	return &CustomerUsecase{repo: repo, log: log.NewHelper(logger)}
}

func (uc *CustomerUsecase) CreateReview(ctx context.Context, param *CreateReviewParam) (int64, error) {
	uc.log.WithContext(ctx).Debugf("[biz] CreateReview param:%v", param)
	// 1. 业务参数处理
	// 2.1 通过用户服务获取用户id
	param.UserId = 123

	// 2. 限流: 同一用户 1 分钟最多评价 10 次
	ok, err := uc.repo.LimitUserAction(ctx, int(param.UserId), 600000, 10)
	if err != nil {
		uc.log.Errorf("[biz] CreateReview 请求redis失败: %v", err)
		return 0, err
	}

	if !ok {
		return 0, v1.ErrorRateLimited("同用户 %ds 最多评价 %d 次", 60, 10)
	}

	// 3. 调用data层 创建review
	return uc.repo.CreateReview(ctx, param)
}
