package calculation

import (
	"fmt"
	"math/big"
	"sort"

	"github.com/wlachs/wstonks/pkg/asset"
)

// GetAssetReturnMap calculates the current return on all quantities contained in the transaction.Context with the help of the live asset
// values retrieved from the asset.Context and maps the quantities to their corresponding current return.
func (ctx *Context) GetAssetReturnMap() (map[*asset.Asset]*big.Rat, error) {
	txCtx := ctx.TransactionContext

	if txCtx == nil {
		return nil, fmt.Errorf("transaction context is missing")
	}

	assetWorthMap, err := ctx.GetAssetWorthMap()
	if err != nil {
		return nil, err
	}

	m := map[*asset.Asset]*big.Rat{}
	assetInitialMap := txCtx.GetAssetKeyInitialWorthMap()

	for a, currentWorth := range assetWorthMap {
		initialWorth, ok := assetInitialMap[a.Id]
		if ok {
			ret := big.NewRat(0, 1)
			ret.Set(currentWorth)
			ret.Sub(ret, initialWorth)
			m[a] = ret
		}
	}

	return m, nil
}

// GetAssetPositionReturnMap calculates the current return on all different positions of all assets with the help of the live asset
// values retrieved from the asset.Context and maps the positions to their corresponding current return.
func (ctx *Context) GetAssetPositionReturnMap() (map[*asset.Asset][]PositionWithReturn, error) {
	assetCtx := ctx.AssetContext
	txCtx := ctx.TransactionContext

	if assetCtx == nil || txCtx == nil {
		return nil, fmt.Errorf("asset or transaction context is missing")
	}

	assets := assetCtx.GetAssetKeyMap()
	m := map[*asset.Asset][]PositionWithReturn{}

	for _, asset := range txCtx.Assets {
		positions, err := txCtx.GetAssetKeyPositions(asset.Id)
		if err != nil {
			return nil, err
		}

		for _, position := range positions {
			currentWorth, err := ctx.GetPositionWorth(position)
			if err != nil {
				return nil, err
			}

			initialWorth := txCtx.GetPositionInitialWorth(position)

			ret := big.NewRat(0, 1)
			ret.Set(currentWorth)
			ret.Sub(ret, initialWorth)

			if _, ok := m[assets[position.Asset.Id]]; !ok {
				m[assets[position.Asset.Id]] = []PositionWithReturn{}
			}

			m[assets[position.Asset.Id]] = append(m[assets[position.Asset.Id]], PositionWithReturn{
				Position: position,
				Return:   ret,
			})

			sort.Slice(m[assets[position.Asset.Id]], func(i, j int) bool {
				return m[assets[position.Asset.Id]][i].Position.Timestamp.Before(m[assets[position.Asset.Id]][j].Position.Timestamp)
			})
		}
	}

	return m, nil
}
