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
	k, ctx := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: ensure params are set with faucet running
	params := types.DefaultParams()
	params.Running = true
	require.NoError(t, k.SetParams(ctx, params))

	// Test 1: Query for address with no requests
	t.Run("no requests", func(t *testing.T) {
		creator := sample.AccAddress()
		resp, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator})
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Empty(t, resp.Requests)
		require.Equal(t, uint64(0), resp.Total)
	})

	// Test 2: Query for address with requests
	t.Run("with requests", func(t *testing.T) {
		creator := sample.AccAddress()

		// Make some requests
		amounts := []uint64{100_000, 200_000, 150_000}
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

		// Query the address
		resp, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator})
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Len(t, resp.Requests, len(amounts))
		require.Equal(t, expectedTotal, resp.Total)

		// Verify each request amount
		for i, req := range resp.Requests {
			require.Equal(t, amounts[i], req.Amount)
		}
	})

	// Test 3: Invalid request (nil)
	t.Run("nil request", func(t *testing.T) {
		_, err := k.ByAddress(ctx, nil)
		require.Error(t, err)
	})

	// Test 4: Invalid address format
	t.Run("invalid address", func(t *testing.T) {
		_, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: "invalid"})
		require.Error(t, err)
	})

	// Test 5: Multiple addresses don't interfere
	t.Run("multiple addresses", func(t *testing.T) {
		creator1 := sample.AccAddress()
		creator2 := sample.AccAddress()

		// Make requests for creator1
		msg1 := &types.MsgRequest{
			Creator: creator1,
			Amount:  100_000,
		}
		_, err := ms.Request(ctx, msg1)
		require.NoError(t, err)

		// Make requests for creator2
		msg2 := &types.MsgRequest{
			Creator: creator2,
			Amount:  500_000,
		}
		_, err = ms.Request(ctx, msg2)
		require.NoError(t, err)

		// Query creator1 - should only have their requests
		resp1, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator1})
		require.NoError(t, err)
		require.Len(t, resp1.Requests, 1)
		require.Equal(t, uint64(100_000), resp1.Total)

		// Query creator2 - should only have their requests
		resp2, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator2})
		require.NoError(t, err)
		require.Len(t, resp2.Requests, 1)
		require.Equal(t, uint64(500_000), resp2.Total)
	})
}

func TestQueryByAddressHeight(t *testing.T) {
	k, ctx := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup
	params := types.DefaultParams()
	params.Running = true
	require.NoError(t, k.SetParams(ctx, params))

	creator := sample.AccAddress()

	// Make a request at a specific block height
	ctx = ctx.WithBlockHeight(100)
	msg := &types.MsgRequest{
		Creator: creator,
		Amount:  100_000,
	}
	_, err := ms.Request(sdk.WrapSDKContext(ctx), msg)
	require.NoError(t, err)

	// Query and verify height is recorded
	resp, err := k.ByAddress(ctx, &types.QueryByAddressRequest{Address: creator})
	require.NoError(t, err)
	require.Len(t, resp.Requests, 1)
	require.Equal(t, int64(100), resp.Requests[0].Height)
}
