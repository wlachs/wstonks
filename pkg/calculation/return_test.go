package calculation_test

import (
	"log"
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/wlachs/wstonks/pkg/asset"
	assetio "github.com/wlachs/wstonks/pkg/asset/io"
	"github.com/wlachs/wstonks/pkg/calculation"
	"github.com/wlachs/wstonks/pkg/transaction"
	txio "github.com/wlachs/wstonks/pkg/transaction/io"
)

// returnTestSuite contains context information for testing return calculation.
type returnTestSuite struct {
	suite.Suite
	ctx *calculation.Context
}

// TestReturnTestSuite initializes and executes the test suite.
func TestReturnTestSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(returnTestSuite))
}

// SetupTest runs before each test case.
func (suite *returnTestSuite) SetupTest() {
	txCtx := transaction.Context{}
	txCsv := txio.TxCsvLoader{Path: "../../test/data/io/transactions/smoke_sales.csv"}
	err := txCsv.Load(&txCtx)

	if err != nil {
		assert.Failf(suite.T(), "failed to load transaction context: %s", err.Error())
	}

	assetCtx := asset.Context{}
	assetCsv := assetio.LiveAssetCsvLoader{Path: "../../test/data/io/assets/smoke_sales.csv"}
	err = assetCsv.Load(&assetCtx)

	if err != nil {
		assert.Failf(suite.T(), "failed to load asset context: %s", err.Error())
	}

	suite.ctx = &calculation.Context{
		AssetContext:       &assetCtx,
		TransactionContext: &txCtx,
	}
}

// positionWithReturn represents a position along with its calculated return.
type positionWithReturn struct {
	transaction.Position
	Return *big.Rat
}

// TestGetPositionReturnMap_All calculates position returns.
func (suite *returnTestSuite) TestGetPositionReturnMap_All() {
	returns, err := suite.ctx.GetPositionReturnMap()
	assets := suite.ctx.AssetContext.GetAssetKeyMap()

	assert.NoError(suite.T(), err, "should not return error")

	m := map[*asset.Asset][]positionWithReturn{}

	for position, ret := range returns {
		qty, _ := position.Quantity.Float64()
		unitPrice, _ := position.UnitPrice.Float64()
		retFloat, _ := ret.Float64()
		log.Printf("position: %v, %v, %v, %v, return: %v", position.Asset.Id, qty, unitPrice, position.Timestamp, retFloat)

		m[assets[position.Asset.Id]] = append(m[assets[position.Asset.Id]], positionWithReturn{
			Position: position,
			Return:   ret,
		})
	}

	assert.Len(suite.T(), m, 5, "should have returns for 5 assets")
	assert.Equal(suite.T(), 1, len(m[assets["A"]]), "should have 1 positions for A")
	assert.Equal(suite.T(), big.NewRat(15, 1), m[assets["A"]][0].Quantity, "should have quantity of 15 for A")
	assert.Equal(suite.T(), big.NewRat(106851, 1000), m[assets["A"]][0].Return, "should have return of 106.851 for A")
	assert.Equal(suite.T(), 1, len(m[assets["B"]]), "should have 1 positions for B")
	assert.Equal(suite.T(), 2, len(m[assets["C"]]), "should have 2 positions for C")
	assert.Equal(suite.T(), 2, len(m[assets["D"]]), "should have 2 positions for D")
	assert.Equal(suite.T(), 2, len(m[assets["E"]]), "should have 2 positions for E")
}
