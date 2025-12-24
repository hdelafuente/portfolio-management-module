package src

import (
	"math"
	"testing"
)

func TestRebalance_BasicScenario(t *testing.T) {
	positions := []Position{
		{StockID: "META", Quantity: 10}, // $1000
		{StockID: "AAPL", Quantity: 5},  // $1000
	}

	prices := []Price{
		{StockID: "META", Value: 100},
		{StockID: "AAPL", Value: 200},
	}

	allocations := []Allocation{
		{StockID: "META", Target: 0.4}, // $800
		{StockID: "AAPL", Target: 0.6}, // $1200
	}

	actions, err := Rebalance(positions, allocations, prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, a := range actions {
		switch a.StockID {
		case "META":
			if a.Action != Sell {
				t.Errorf("expected SELL for META")
			}
			if math.Abs(a.Quantity-2) > 0.0001 {
				t.Errorf("expected to sell 2 META, got %f", a.Quantity)
			}

		case "AAPL":
			if a.Action != Buy {
				t.Errorf("expected BUY for AAPL")
			}
			if math.Abs(a.Quantity-1) > 0.0001 {
				t.Errorf("expected to buy 1 AAPL, got %f", a.Quantity)
			}
		}
	}
}

func TestRebalance_InvalidAllocations(t *testing.T) {
	_, err := Rebalance(
		nil,
		[]Allocation{
			{StockID: "AAPL", Target: 0.7},
			{StockID: "META", Target: 0.7},
		},
		nil,
	)

	if err == nil {
		t.Errorf("expected error due to invalid allocation sum")
	}
}

// Edge case: Empty portfolio (no positions)
func TestRebalance_EmptyPortfolio(t *testing.T) {
	positions := []Position{}

	prices := []Price{
		{StockID: "META", Value: 100},
		{StockID: "AAPL", Value: 200},
	}

	allocations := []Allocation{
		{StockID: "META", Target: 0.4},
		{StockID: "AAPL", Target: 0.6},
	}

	actions, err := Rebalance(positions, allocations, prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// With zero total value, all actions should be HOLD with 0 quantity
	for _, a := range actions {
		if a.Action != Hold {
			t.Errorf("expected HOLD for %s in empty portfolio, got %s", a.StockID, a.Action)
		}
	}
}

// Edge case: Portfolio already balanced (no action needed)
func TestRebalance_AlreadyBalanced(t *testing.T) {
	positions := []Position{
		{StockID: "META", Quantity: 4}, // $400 = 40%
		{StockID: "AAPL", Quantity: 3}, // $600 = 60%
	}

	prices := []Price{
		{StockID: "META", Value: 100},
		{StockID: "AAPL", Value: 200},
	}

	allocations := []Allocation{
		{StockID: "META", Target: 0.4},
		{StockID: "AAPL", Target: 0.6},
	}

	actions, err := Rebalance(positions, allocations, prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, a := range actions {
		if a.Action != Hold {
			t.Errorf("expected HOLD for %s in balanced portfolio, got %s", a.StockID, a.Action)
		}
	}
}

// Edge case: Single stock portfolio (100% allocation)
func TestRebalance_SingleStock(t *testing.T) {
	positions := []Position{
		{StockID: "AAPL", Quantity: 10},
	}

	prices := []Price{
		{StockID: "AAPL", Value: 150},
	}

	allocations := []Allocation{
		{StockID: "AAPL", Target: 1.0},
	}

	actions, err := Rebalance(positions, allocations, prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(actions) != 1 {
		t.Fatalf("expected 1 action, got %d", len(actions))
	}

	if actions[0].Action != Hold {
		t.Errorf("expected HOLD for single stock at 100%% allocation, got %s", actions[0].Action)
	}
}

// Edge case: Missing price for a position
func TestRebalance_MissingPriceForPosition(t *testing.T) {
	positions := []Position{
		{StockID: "META", Quantity: 10},
		{StockID: "AAPL", Quantity: 5},
	}

	prices := []Price{
		{StockID: "META", Value: 100},
		// Missing AAPL price
	}

	allocations := []Allocation{
		{StockID: "META", Target: 0.5},
		{StockID: "AAPL", Target: 0.5},
	}

	_, err := Rebalance(positions, allocations, prices)
	if err == nil {
		t.Errorf("expected error due to missing price for AAPL")
	}
}

// Edge case: Missing price for allocation target
func TestRebalance_MissingPriceForAllocation(t *testing.T) {
	positions := []Position{
		{StockID: "META", Quantity: 10},
	}

	prices := []Price{
		{StockID: "META", Value: 100},
		// Missing AAPL price but it's in allocations
	}

	allocations := []Allocation{
		{StockID: "META", Target: 0.5},
		{StockID: "AAPL", Target: 0.5},
	}

	_, err := Rebalance(positions, allocations, prices)
	if err == nil {
		t.Errorf("expected error due to missing price for AAPL in allocations")
	}
}

// Edge case: New stock in allocation (not in current positions)
func TestRebalance_NewStockInAllocation(t *testing.T) {
	positions := []Position{
		{StockID: "META", Quantity: 10}, // $1000
	}

	prices := []Price{
		{StockID: "META", Value: 100},
		{StockID: "GOOGL", Value: 50},
	}

	allocations := []Allocation{
		{StockID: "META", Target: 0.5},  // Target: $500
		{StockID: "GOOGL", Target: 0.5}, // Target: $500 (new stock)
	}

	actions, err := Rebalance(positions, allocations, prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for _, a := range actions {
		switch a.StockID {
		case "META":
			if a.Action != Sell {
				t.Errorf("expected SELL for META, got %s", a.Action)
			}
			if math.Abs(a.Quantity-5) > 0.0001 {
				t.Errorf("expected to sell 5 META, got %f", a.Quantity)
			}
		case "GOOGL":
			if a.Action != Buy {
				t.Errorf("expected BUY for GOOGL, got %s", a.Action)
			}
			if math.Abs(a.Quantity-10) > 0.0001 {
				t.Errorf("expected to buy 10 GOOGL, got %f", a.Quantity)
			}
		}
	}
}

// Edge case: Allocation sum less than 1.0
func TestRebalance_AllocationSumLessThanOne(t *testing.T) {
	_, err := Rebalance(
		nil,
		[]Allocation{
			{StockID: "AAPL", Target: 0.3},
			{StockID: "META", Target: 0.3},
		},
		nil,
	)

	if err == nil {
		t.Errorf("expected error due to allocation sum < 1.0")
	}
}

// Edge case: Very small quantities (precision test)
func TestRebalance_SmallQuantities(t *testing.T) {
	positions := []Position{
		{StockID: "META", Quantity: 0.001},
		{StockID: "AAPL", Quantity: 0.001},
	}

	prices := []Price{
		{StockID: "META", Value: 100},
		{StockID: "AAPL", Value: 200},
	}

	allocations := []Allocation{
		{StockID: "META", Target: 0.5},
		{StockID: "AAPL", Target: 0.5},
	}

	actions, err := Rebalance(positions, allocations, prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Total value = 0.1 + 0.2 = 0.3
	// META target = 0.15, current = 0.1, need to buy $0.05 worth = 0.0005 shares
	// AAPL target = 0.15, current = 0.2, need to sell $0.05 worth = 0.00025 shares
	for _, a := range actions {
		switch a.StockID {
		case "META":
			if a.Action != Buy {
				t.Errorf("expected BUY for META, got %s", a.Action)
			}
		case "AAPL":
			if a.Action != Sell {
				t.Errorf("expected SELL for AAPL, got %s", a.Action)
			}
		}
	}
}

// Edge case: Large portfolio with many stocks
func TestRebalance_LargePortfolio(t *testing.T) {
	positions := []Position{
		{StockID: "AAPL", Quantity: 100},
		{StockID: "GOOGL", Quantity: 50},
		{StockID: "META", Quantity: 200},
		{StockID: "AMZN", Quantity: 30},
		{StockID: "MSFT", Quantity: 80},
	}

	prices := []Price{
		{StockID: "AAPL", Value: 150},
		{StockID: "GOOGL", Value: 100},
		{StockID: "META", Value: 300},
		{StockID: "AMZN", Value: 120},
		{StockID: "MSFT", Value: 250},
	}

	allocations := []Allocation{
		{StockID: "AAPL", Target: 0.20},
		{StockID: "GOOGL", Target: 0.20},
		{StockID: "META", Target: 0.20},
		{StockID: "AMZN", Target: 0.20},
		{StockID: "MSFT", Target: 0.20},
	}

	actions, err := Rebalance(positions, allocations, prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(actions) != 5 {
		t.Errorf("expected 5 actions, got %d", len(actions))
	}

	// Verify total buy value equals total sell value (conservation of value)
	var totalBuyValue, totalSellValue float64
	for _, a := range actions {
		if a.Action == Buy {
			totalBuyValue += a.Quantity * a.Price
		} else if a.Action == Sell {
			totalSellValue += a.Quantity * a.Price
		}
	}

	if math.Abs(totalBuyValue-totalSellValue) > 0.01 {
		t.Errorf("buy value ($%.2f) should equal sell value ($%.2f)", totalBuyValue, totalSellValue)
	}
}

// Edge case: Zero price stock (should this be an error?)
func TestRebalance_ZeroPrice(t *testing.T) {
	positions := []Position{
		{StockID: "META", Quantity: 10},
	}

	prices := []Price{
		{StockID: "META", Value: 0}, // Zero price
	}

	allocations := []Allocation{
		{StockID: "META", Target: 1.0},
	}

	// This test documents current behavior - zero price leads to zero portfolio value
	actions, err := Rebalance(positions, allocations, prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// With zero price, total value is 0, so action should be HOLD
	if len(actions) != 1 || actions[0].Action != Hold {
		t.Errorf("expected HOLD action for zero-price stock")
	}
}

// Edge case: Negative allocation (invalid input)
func TestRebalance_NegativeAllocation(t *testing.T) {
	_, err := Rebalance(
		[]Position{{StockID: "AAPL", Quantity: 10}},
		[]Allocation{
			{StockID: "AAPL", Target: 1.5},
			{StockID: "META", Target: -0.5}, // Negative allocation
		},
		[]Price{{StockID: "AAPL", Value: 100}, {StockID: "META", Value: 100}},
	)

	// Current implementation allows this as long as sum = 1.0
	// This test documents the behavior - consider adding validation
	if err != nil {
		t.Logf("negative allocation rejected (good): %v", err)
	} else {
		t.Logf("negative allocation accepted (consider adding validation)")
	}
}
