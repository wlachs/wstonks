package calculation_test

import (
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

// TestGetAssetPositionReturnMap_All calculates position returns.
func (suite *returnTestSuite) TestGetAssetPositionReturnMap_All() {
	returns, err := suite.ctx.GetAssetPositionReturnMap()
	assets := suite.ctx.AssetContext.GetAssetKeyMap()

	assert.NoError(suite.T(), err, "should not return error")
	assert.Len(suite.T(), returns, 5, "should have returns for 5 assets")
	assert.Equal(suite.T(), 1, len(returns[assets["A"]]), "should have 1 positions for A")
	assert.Equal(suite.T(), 1, len(returns[assets["B"]]), "should have 1 positions for B")
	assert.Equal(suite.T(), 2, len(returns[assets["C"]]), "should have 2 positions for C")
	assert.Equal(suite.T(), 2, len(returns[assets["D"]]), "should have 2 positions for D")
	assert.Equal(suite.T(), 2, len(returns[assets["E"]]), "should have 2 positions for E")

	assert.Equal(suite.T(), big.NewRat(15, 1), returns[assets["A"]][0].Position.Quantity, "should have quantity of 15 for A")
	assert.Equal(suite.T(), big.NewRat(106851, 1000), returns[assets["A"]][0].Return, "should have return of 106.851 for A")

	assert.True(suite.T(), returns[assets["C"]][0].Position.Timestamp.Before(returns[assets["C"]][1].Position.Timestamp), "positions should be sorted by timestamp")
}

// TestGetAssetPositionReturnMap_Missing_Asset calculates position returns with an asset with missing current value.
func (suite *returnTestSuite) TestGetAssetPositionReturnMap_Missing_Asset() {
	assetCtx := asset.Context{}
	assetCsv := assetio.LiveAssetCsvLoader{Path: "../../test/data/io/assets/smoke.csv"}
	err := assetCsv.Load(&assetCtx)

	if err != nil {
		assert.Failf(suite.T(), "failed to load asset context: %s", err.Error())
	}

	suite.ctx = &calculation.Context{
		AssetContext:       &assetCtx,
		TransactionContext: suite.ctx.TransactionContext,
	}

	_, err = suite.ctx.GetAssetPositionReturnMap()
	assert.EqualError(suite.T(), err, "no unit price found for asset C", "should return error")
}
