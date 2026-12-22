package calculation

import (
	"math/big"

	"github.com/wlachs/wstonks/pkg/transaction"
)

// PositionWithReturn is a struct that combines a transaction.Position with its corresponding return value to simplify calculations.
type PositionWithReturn struct {
	transaction.Position
	Return *big.Rat
}
