package service

import (
	"context"

	pb "review-c/api/customer/v1"
	"review-c/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
)

type CustomerService struct {
	pb.UnimplementedCustomerServer

	uc  *biz.CustomerUsecase
	log *log.Helper
}

func NewCustomerService(uc *biz.CustomerUsecase, logger log.Logger) *CustomerService {
	return &CustomerService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

func (c *CustomerService) CreateReview(ctx context.Context, req *pb.CreateReviewRequest) (*pb.CreateReviewReply, error) {
	c.log.WithContext(ctx).Debug("[service] CreateReview")

	reviewId, err := c.uc.CreateReview(ctx, &biz.CreateReviewParam{
		OrderId:      req.GetOrderId(),
		Score:        req.GetScore(),
		ServiceScore: req.GetServiceScore(),
		ExpressScore: req.GetExpressScore(),
		Content:      req.GetContent(),
		Anonymous:    req.GetAnonymous(),
	})

	if err != nil {
		return nil, err
	}

	return &pb.CreateReviewReply{ReviewId: reviewId}, nil
}
