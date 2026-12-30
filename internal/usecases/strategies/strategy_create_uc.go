package strategies

import (
	"context"
	"strings"

	"github.com/quinn9x/trader-monorepo/internal/domain"
	"github.com/quinn9x/trader-monorepo/internal/ports"
	"github.com/quinn9x/trader-monorepo/pkg/apierrors"
)

type CreateUC interface {
	Handle(ctx context.Context, req *CreateStrategyRequest) (*CreateStrategyResponse, error)
}

type CreateStrategyRequest struct {
	Name        string
	Description string
}

type CreateStrategyResponse struct {
	StrategyID string
}

type strategyCreateUC struct {
	strategiesRepo ports.StrategiesRepository
}

func NewCreateUC(strategiesRepo ports.StrategiesRepository) CreateUC {
	result := &strategyCreateUC{
		strategiesRepo: strategiesRepo,
	}

	return result
}

func (uc *strategyCreateUC) Handle(ctx context.Context, req *CreateStrategyRequest) (*CreateStrategyResponse, error) {
	strategy, err := uc.fromCreateStrategyReqToStrategy(req)
	if err != nil {
		return nil, err
	}

	strategyID, err := uc.strategiesRepo.Insert(ctx, strategy)
	if err != nil {
		return nil, err
	}

	response := &CreateStrategyResponse{
		StrategyID: strategyID,
	}

	return response, nil
}

func (uc *strategyCreateUC) fromCreateStrategyReqToStrategy(req *CreateStrategyRequest) (*domain.Strategy, error) {
	if req == nil {
		return nil, apierrors.NewBadRequestError("invalid request")
	}

	if req.Name = strings.TrimSpace(req.Name); req.Name == "" {
		return nil, apierrors.NewBadRequestError("invalid name")
	}

	result := &domain.Strategy{
		Name:        req.Name,
		Description: req.Description,
	}

	return result, nil
}
