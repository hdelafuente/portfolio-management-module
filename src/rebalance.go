package src

import (
	"errors"
	"fmt"
	"math"
)

// Rebalance calculates which stocks should be bought or sold in order to
// match the target allocation of the portfolio.
//
// Assumptions:
// - Fractional shares are allowed
// - No transaction fees or taxes
// - No cash position (fully invested portfolio)
// - Rebalancing is done using current prices in a single step
func Rebalance(
	positions []Position,
	allocations []Allocation,
	prices []Price,
) ([]RebalanceAction, error) {

	const epsilon = 0.0001

	positionMap := make(map[StockID]float64)
	for _, p := range positions {
		positionMap[p.StockID] = p.Quantity
	}

	priceMap := make(map[StockID]float64)
	for _, p := range prices {
		priceMap[p.StockID] = p.Value
	}

	allocationMap := make(map[StockID]float64)
	var allocationSum float64
	for _, a := range allocations {
		allocationMap[a.StockID] = a.Target
		allocationSum += a.Target
	}

	if math.Abs(allocationSum-1.0) > epsilon {
		return nil, errors.New("allocations must sum to 1.0")
	}

	// 1. Calculate total portfolio value
	totalValue := 0.0
	for stockID, qty := range positionMap {
		price, ok := priceMap[stockID]
		if !ok {
			return nil, fmt.Errorf("missing price for stock %s", stockID)
		}
		totalValue += qty * price
	}

	// 2. Calculate rebalance actions
	var actions []RebalanceAction

	for stockID, targetPct := range allocationMap {
		price, ok := priceMap[stockID]
		if !ok {
			return nil, fmt.Errorf("missing price for stock %s", stockID)
		}

		currentQty := positionMap[stockID]
		currentValue := currentQty * price

		targetValue := totalValue * targetPct
		deltaValue := targetValue - currentValue

		if math.Abs(deltaValue) <= epsilon {
			actions = append(actions, RebalanceAction{
				StockID: stockID,
				Action:  Hold,
				Price:   price,
			})
			continue
		}

		deltaQty := deltaValue / price

		actionType := Buy
		if deltaQty < 0 {
			actionType = Sell
			deltaQty = math.Abs(deltaQty)
		}

		actions = append(actions, RebalanceAction{
			StockID:  stockID,
			Action:   actionType,
			Quantity: deltaQty,
			Price:    price,
		})
	}

	return actions, nil
}
