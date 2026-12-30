package cli

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/service/budgets"
	"github.com/aws/aws-sdk-go-v2/service/budgets/types"
)

func (c *client) costs(ctx context.Context) (any, error) {
	if c.BudgetName == "" {
		return nil, errors.New("add budgetName to your operator profile to view a configured AWS budget")
	}
	cfg := c.cfg
	cfg.Region = "us-east-1"
	result, err := budgets.NewFromConfig(cfg).DescribeBudget(ctx, &budgets.DescribeBudgetInput{AccountId: &c.account, BudgetName: &c.BudgetName})
	if err != nil {
		return nil, err
	}
	b := result.Budget
	if b == nil {
		return nil, errors.New("no budget returned by AWS")
	}
	var actual, forecast *types.Spend
	if b.CalculatedSpend != nil {
		actual = b.CalculatedSpend.ActualSpend
		forecast = b.CalculatedSpend.ForecastedSpend
	}
	return map[string]any{"scope": "Configured AWS budget, including all services within its filters", "name": c.BudgetName, "period": b.TimeUnit, "target": b.BudgetLimit, "actual": actual, "forecast": forecast}, nil
}
