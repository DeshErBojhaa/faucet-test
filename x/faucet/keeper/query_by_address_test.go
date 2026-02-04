package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	keepertest "testchain/testutil/keeper"
	"testchain/testutil/sample"
	"testchain/x/faucet/keeper"
	"testchain/x/faucet/types"
)

func TestQueryByAddress(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(ms types.MsgServer, ctx sdk.Context) *types.QueryByAddressRequest
		assert  func(t *testing.T, k keeper.Keeper, ctx sdk.Context, resp *types.QueryByAddressResponse)
		wantErr bool
	}{
		{
			name: "no requests",
			setup: func(ms types.MsgServer, ctx sdk.Context) *types.QueryByAddressRequest {
				return &types.QueryByAddressRequest{Address: sample.AccAddress()}
			},
			assert: func(t *testing.T, k keeper.Keeper, ctx sdk.Context, resp *types.QueryByAddressResponse) {
				require.NotNil(t, resp)
				require.Empty(t, resp.Requests)
				require.Zero(t, resp.Total)
			},
		},
		{
			name: "with requests",
			setup: func(ms types.MsgServer, ctx sdk.Context) *types.QueryByAddressRequest {
				creator := sample.AccAddress()
				amounts := []uint64{
					types.DefaultMinPerRequest,
					types.DefaultMinPerRequest + 50_000,
					types.DefaultMinPerRequest + 100_000,
				}

				for _, amount := range amounts {
					_, err := ms.Request(ctx, &types.MsgRequest{
						Creator: creator,
						Amount:  amount,
					})
					require.NoError(t, err)
				}

				return &types.QueryByAddressRequest{Address: creator}
			},
			assert: func(t *testing.T, k keeper.Keeper, ctx sdk.Context, resp *types.QueryByAddressResponse) {
				require.NotNil(t, resp)
				require.Len(t, resp.Requests, 3)
				require.Equal(t, types.DefaultMinPerRequest+types.DefaultMinPerRequest+50_000+types.DefaultMinPerRequest+100_000, resp.Total)
				require.Equal(t, types.DefaultMinPerRequest, resp.Requests[0].Amount)
				require.Equal(t, types.DefaultMinPerRequest+50_000, resp.Requests[1].Amount)
				require.Equal(t, types.DefaultMinPerRequest+100_000, resp.Requests[2].Amount)
			},
		},
		{
			name: "nil request",
			setup: func(ms types.MsgServer, ctx sdk.Context) *types.QueryByAddressRequest {
				return nil
			},
			wantErr: true,
		},
		{
			name: "invalid address",
			setup: func(ms types.MsgServer, ctx sdk.Context) *types.QueryByAddressRequest {
				return &types.QueryByAddressRequest{Address: "invalid"}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k, ctx := keepertest.FaucetKeeper(t)
			ms := keeper.NewMsgServerImpl(k)

			params := types.DefaultParams()
			params.Running = true
			require.NoError(t, k.SetParams(ctx, params))

			req := tt.setup(ms, ctx)
			resp, err := k.ByAddress(ctx, req)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			tt.assert(t, k, ctx, resp)
		})
	}
}

func TestQueryByAddress_MultipleAddresses(t *testing.T) {
	k, ctx := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	params := types.DefaultParams()
	params.Running = true
	require.NoError(t, k.SetParams(ctx, params))

	creator1 := sample.AccAddress()
	creator2 := sample.AccAddress()

	_, err := ms.Request(ctx, &types.MsgRequest{
		Creator: creator1,
		Amount:  types.DefaultMinPerRequest + 50_000,
	})
	require.NoError(t, err)

	_, err = ms.Request(ctx, &types.MsgRequest{
		Creator: creator2,
		Amount:  types.DefaultMinPerRequest,
	})
	require.NoError(t, err)

	resp1, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator1})
	require.NoError(t, err)
	require.Len(t, resp1.Requests, 1)
	require.Equal(t, types.DefaultMinPerRequest+50_000, resp1.Total)

	resp2, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator2})
	require.NoError(t, err)
	require.Len(t, resp2.Requests, 1)
	require.Equal(t, types.DefaultMinPerRequest, resp2.Total)
}

func TestQueryByAddressHeight(t *testing.T) {
	k, ctx := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	params := types.DefaultParams()
	params.Running = true
	require.NoError(t, k.SetParams(ctx, params))

	creator := sample.AccAddress()

	ctx = ctx.WithBlockHeight(100)
	msg := &types.MsgRequest{
		Creator: creator,
		Amount:  types.DefaultMinPerRequest,
	}
	_, err := ms.Request(ctx, msg)
	require.NoError(t, err)

	resp, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator})
	require.NoError(t, err)
	require.Len(t, resp.Requests, 1)
	require.Equal(t, int64(100), resp.Requests[0].Height)
}
