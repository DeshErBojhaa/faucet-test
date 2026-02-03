package faucet

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"testchain/x/faucet/keeper"
	"testchain/x/faucet/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func InitGenesis(ctx sdk.Context, k keeper.Keeper, genState types.GenesisState) {
	// Set module parameters
	if err := k.SetParams(ctx, genState.Params); err != nil {
		panic(err)
	}

	// Import address requests from genesis
	for _, ar := range genState.AddressRequests {
		address, err := sdk.AccAddressFromBech32(ar.Address)
		if err != nil {
			panic(err)
		}

		// Set total for address
		k.SetAddressTotal(ctx, address, ar.Total)

		// Import each request
		for _, req := range ar.Requests {
			if err := k.AppendRequest(ctx, address, req.Amount, req.Height); err != nil {
				panic(err)
			}
		}
	}
}

// ExportGenesis returns the module's exported genesis.
func ExportGenesis(ctx sdk.Context, k keeper.Keeper) *types.GenesisState {
	genesis := types.DefaultGenesis()
	genesis.Params = k.GetParams(ctx)

	// Export address requests
	var addressRequests []types.AddressRequests
	k.IterateAllAddressRequests(ctx, func(address sdk.AccAddress, requests []types.FaucetRequest, total uint64) bool {
		addressRequests = append(addressRequests, types.AddressRequests{
			Address:  address.String(),
			Requests: requests,
			Total:    total,
		})
		return false
	})
	genesis.AddressRequests = addressRequests

	return genesis
}
