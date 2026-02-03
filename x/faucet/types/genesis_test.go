package types_test

import (
	"testing"

	"testchain/x/faucet/types"

	"github.com/stretchr/testify/require"
)

func TestGenesisState_Validate(t *testing.T) {
	tests := []struct {
		desc     string
		genState *types.GenesisState
		valid    bool
	}{
		{
			desc:     "default is valid",
			genState: types.DefaultGenesis(),
			valid:    true,
		},
		{
			desc: "valid genesis state with params",
			genState: &types.GenesisState{
				Params:          types.DefaultParams(),
				AddressRequests: []types.AddressRequests{},
			},
			valid: true,
		},
		{
			desc: "invalid params - zero max per address",
			genState: &types.GenesisState{
				Params: types.Params{
					MaxPerAddress: 0,
					MaxPerRequest: 100,
					Running:       true,
				},
			},
			valid: false,
		},
		{
			desc: "invalid params - max per request exceeds max per address",
			genState: &types.GenesisState{
				Params: types.Params{
					MaxPerAddress: 100,
					MaxPerRequest: 200,
					Running:       true,
				},
			},
			valid: false,
		},
		{
			desc: "valid genesis with address requests",
			genState: &types.GenesisState{
				Params: types.DefaultParams(),
				AddressRequests: []types.AddressRequests{
					{
						Address: "cosmos1qyqszqgpqyqszqgpqyqszqgpqyqszqgpjnp7du",
						Requests: []types.FaucetRequest{
							{Amount: 100, Height: 1},
							{Amount: 200, Height: 2},
						},
						Total: 300,
					},
				},
			},
			valid: true,
		},
		{
			desc: "invalid - total mismatch",
			genState: &types.GenesisState{
				Params: types.DefaultParams(),
				AddressRequests: []types.AddressRequests{
					{
						Address: "cosmos1qyqszqgpqyqszqgpqyqszqgpqyqszqgpjnp7du",
						Requests: []types.FaucetRequest{
							{Amount: 100, Height: 1},
						},
						Total: 999, // Doesn't match sum of requests
					},
				},
			},
			valid: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			err := tc.genState.Validate()
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
