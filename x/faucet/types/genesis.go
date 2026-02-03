package types

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// DefaultIndex is the default global index
const DefaultIndex uint64 = 1

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:          DefaultParams(),
		AddressRequests: []AddressRequests{},
	}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	// Validate params
	if err := gs.Params.Validate(); err != nil {
		return err
	}

	// Validate address requests
	seenAddresses := make(map[string]bool)
	for _, ar := range gs.AddressRequests {
		// Validate address format
		if _, err := sdk.AccAddressFromBech32(ar.Address); err != nil {
			return fmt.Errorf("invalid address %s: %w", ar.Address, err)
		}

		// Check for duplicate addresses
		if seenAddresses[ar.Address] {
			return fmt.Errorf("duplicate address in genesis: %s", ar.Address)
		}
		seenAddresses[ar.Address] = true

		// Validate total matches sum of requests
		var sum uint64
		for _, req := range ar.Requests {
			if req.Amount == 0 {
				return fmt.Errorf("invalid request amount 0 for address %s", ar.Address)
			}
			sum += req.Amount
		}
		if sum != ar.Total {
			return fmt.Errorf("total mismatch for address %s: sum of requests %d != total %d", ar.Address, sum, ar.Total)
		}
	}

	return nil
}
