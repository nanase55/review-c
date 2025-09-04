package service

import (
	"context"

	v1 "review-c/api/customer/v1"
	"review-c/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type CustomerService struct {
	v1.UnimplementedCustomerServer

	uc  *biz.CustomerUsecase
	log *log.Helper
}

func NewCustomerService(uc *biz.CustomerUsecase, logger log.Logger) *CustomerService {
	return &CustomerService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

func (c *CustomerService) CreateReview(ctx context.Context, req *v1.CreateReviewRequest) (*v1.CreateReviewReply, error) {
	c.log.WithContext(ctx).Debug("[service] CreateReview")

	reviewId, err := c.uc.CreateReview(ctx, &biz.CreateReviewParam{
		OrderId:      req.GetOrderId(),
		Score:        req.GetScore(),
		ServiceScore: req.GetServiceScore(),
		ExpressScore: req.GetExpressScore(),
		Content:      req.GetContent(),
		Anonymous:    req.GetAnonymous(),
		PicInfo:      req.GetPicInfo(),
		VideoInfo:    req.GetVideoInfo(),
	})

	if err != nil {
		return nil, err
	}

	return &v1.CreateReviewReply{ReviewId: reviewId}, nil
}

func (c *CustomerService) ListReviewByUserId(ctx context.Context, req *v1.ListReviewByUserIdRequest) (*v1.ListReviewByUserIdReply, error) {
	c.log.WithContext(ctx).Debug("[service] ListReviewByUserId")

	ret, err := c.uc.ListReviewByUserID(ctx, req.GetLastId(), req.GetSize())
	if err != nil {
		return nil, err
	}

	return ret, nil
}
