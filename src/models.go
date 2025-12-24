package src

// StockID represents a stock identifier (e.g. AAPL, META).
type StockID string

// Position represents the current holdings of a stock in the portfolio.
type Position struct {
	StockID  StockID
	Quantity float64
}

// Allocation represents the target percentage allocation for a stock.
type Allocation struct {
	StockID StockID
	Target  float64 // Expected to be between 0.0 and 1.0
}

// Price represents the current price of a stock.
type Price struct {
	StockID StockID
	Value   float64
}

// ActionType represents the rebalance action to perform.
type ActionType string

const (
	Buy  ActionType = "BUY"
	Sell ActionType = "SELL"
	Hold ActionType = "HOLD"
)

// RebalanceAction represents a buy/sell/hold decision for a stock.
type RebalanceAction struct {
	StockID  StockID
	Action   ActionType
	Quantity float64 // Quantity to buy or sell (0 for HOLD)
	Price    float64
}
