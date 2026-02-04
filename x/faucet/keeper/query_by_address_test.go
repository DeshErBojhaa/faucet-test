package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	keepertest "testchain/testutil/keeper"
	"testchain/testutil/sample"
	"testchain/x/faucet/keeper"
	"testchain/x/faucet/types"
)

func TestQueryByAddress(t *testing.T) {
	k, ctx := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	params := types.DefaultParams()
	params.Running = true
	require.NoError(t, k.SetParams(ctx, params))

	// Test 1: address with no requests
	t.Run("no requests", func(t *testing.T) {
		creator := sample.AccAddress()
		resp, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator})
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Empty(t, resp.Requests)
		require.Equal(t, uint64(0), resp.Total)
	})

	// Test 2: address with 3 requests
	t.Run("with requests", func(t *testing.T) {
		creator := sample.AccAddress()

		amounts := []uint64{
			types.DefaultMinPerRequest,
			types.DefaultMinPerRequest + 50_000,
			types.DefaultMinPerRequest + 100_000,
		}
		var expectedTotal uint64
		for _, amount := range amounts {
			msg := &types.MsgRequest{
				Creator: creator,
				Amount:  amount,
			}
			_, err := ms.Request(ctx, msg)
			require.NoError(t, err)
			expectedTotal += amount
		}

		resp, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator})
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Len(t, resp.Requests, len(amounts))
		require.Equal(t, expectedTotal, resp.Total)

		for i, req := range resp.Requests {
			require.Equal(t, amounts[i], req.Amount)
		}
	})

	// Test 3: nil request
	t.Run("nil request", func(t *testing.T) {
		_, err := k.ByAddress(ctx, nil)
		require.Error(t, err)
	})

	// Test 4: invalid address format
	t.Run("invalid address", func(t *testing.T) {
		_, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: "invalid"})
		require.Error(t, err)
	})

	// Test 5: Multiple addresses don't interfere
	// TODO: Move this test to another funciton.
	t.Run("multiple addresses", func(t *testing.T) {
		creator1 := sample.AccAddress()
		creator2 := sample.AccAddress()

		msg := &types.MsgRequest{
			Creator: creator1,
			Amount:  types.DefaultMinPerRequest + 50_000,
		}
		_, err := ms.Request(ctx, msg)
		require.NoError(t, err)

		msg = &types.MsgRequest{
			Creator: creator2,
			Amount:  types.DefaultMinPerRequest,
		}
		_, err = ms.Request(ctx, msg)
		require.NoError(t, err)

		resp1, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator1})
		require.NoError(t, err)
		require.Len(t, resp1.Requests, 1)
		require.Equal(t, types.DefaultMinPerRequest+50_000, resp1.Total)

		resp2, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator2})
		require.NoError(t, err)
		require.Len(t, resp2.Requests, 1)
		require.Equal(t, types.DefaultMinPerRequest, resp2.Total)
	})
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
