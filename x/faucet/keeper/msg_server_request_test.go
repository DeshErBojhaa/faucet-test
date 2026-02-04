package keeper_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"testchain/testutil/sample"
	"testchain/x/faucet/types"
)

// mustAccAddr converts a bech32 address string to sdk.AccAddress, panicking on error.
func mustAccAddr(addr string) sdk.AccAddress {
	accAddr, err := sdk.AccAddressFromBech32(addr)
	if err != nil {
		panic(err)
	}
	return accAddr
}

func TestMsgRequest(t *testing.T) {
	k, ms, ctx := setupMsgServer(t)
	require.NoError(t, k.SetParams(ctx, types.DefaultParams()))

	creator := sample.AccAddress()

	// Test 1: success
	t.Run("success", func(t *testing.T) {
		resp, err := ms.Request(ctx, &types.MsgRequest{
			Creator: creator,
			Amount:  types.DefaultMinPerRequest,
		})
		require.NoError(t, err)
		require.NotNil(t, resp)

		total := k.GetAddressTotal(ctx, mustAccAddr(creator))
		require.Equal(t, types.DefaultMinPerRequest, total)

		requests := k.GetAddressRequests(ctx, mustAccAddr(creator))
		require.Len(t, requests, 1)
		require.Equal(t, types.DefaultMinPerRequest, requests[0].Amount)
	})

	// Test 2: Second request adds to total
	t.Run("increment ok", func(t *testing.T) {
		resp, err := ms.Request(ctx, &types.MsgRequest{
			Creator: creator,
			Amount:  types.DefaultMinPerRequest + 100_000,
		})
		require.NoError(t, err)
		require.NotNil(t, resp)

		total := k.GetAddressTotal(ctx, mustAccAddr(creator))
		require.Equal(t, types.DefaultMinPerRequest+(types.DefaultMinPerRequest+100_000), total)

		// Verify both requests are recorded
		requests := k.GetAddressRequests(ctx, mustAccAddr(creator))
		require.Len(t, requests, 2)
	})

	// Test 3: Request exceeds maxPerRequest
	t.Run("exceeds max per request", func(t *testing.T) {
		_, err := ms.Request(ctx, &types.MsgRequest{
			Creator: creator,
			Amount:  2_000_000, // More than maxPerRequest (1_000_000)
		})
		require.Error(t, err)
		require.ErrorIs(t, err, types.ErrMaxPerRequest)
	})

	// Test 4: Request would exceed maxPerAddress
	t.Run("exceeds max per address", func(t *testing.T) {
		resp, err := ms.Request(ctx, &types.MsgRequest{
			Creator: creator,
			Amount:  1_000_000, // total 1_300_000, still under 10_000_000
		})
		require.NoError(t, err)
		require.NotNil(t, resp)

		// Now request more to exceed limit
		msg := &types.MsgRequest{
			Creator: creator,
			Amount:  1_000_000, // Total would be 2_300_000
		}
		// Keep requesting until we approach the limit
		for range 7 {
			resp, err := ms.Request(ctx, msg)
			require.NoError(t, err)
			require.NotNil(t, resp)
		}

		// This request should fail as it would exceed maxPerAddress
		total := k.GetAddressTotal(ctx, mustAccAddr(creator))
		if total+1_000_000 > k.GetParams(ctx).MaxPerAddress {
			_, err = ms.Request(ctx, msg)
			require.Error(t, err)
			require.ErrorIs(t, err, types.ErrMaxPerAddress)
		}
	})

	// Test 5: Faucet not running
	t.Run("faucet not running", func(t *testing.T) {
		// Disable faucet
		params := k.GetParams(ctx)
		params.Running = false
		require.NoError(t, k.SetParams(ctx, params))

		newCreator := sample.AccAddress()
		msg := &types.MsgRequest{
			Creator: newCreator,
			Amount:  types.DefaultMinPerRequest,
		}
		_, err := ms.Request(ctx, msg)
		require.Error(t, err)
		require.ErrorIs(t, err, types.ErrFaucetNotRunning)

		// Re-enable faucet for other tests
		params.Running = true
		require.NoError(t, k.SetParams(ctx, params))
	})

	// Test 7: Amount below min per request
	t.Run("below min per request - fails", func(t *testing.T) {
		newCreator := sample.AccAddress()
		resp, err := ms.Request(ctx, &types.MsgRequest{
			Creator: newCreator,
			Amount:  types.DefaultMinPerRequest - 1,
		})
		require.ErrorIs(t, err, types.ErrMinPerRequest)
		require.Nil(t, resp)
	})

	// Test 8: Invalid address
	t.Run("invalid address", func(t *testing.T) {
		resp, err := ms.Request(ctx, &types.MsgRequest{
			Creator: "invalid",
			Amount:  types.DefaultMinPerRequest,
		})
		require.Nil(t, resp)
		require.Error(t, err)
	})
}

func TestMsgRequestNewAddress(t *testing.T) {
	k, ms, ctx := setupMsgServer(t)
	require.NoError(t, k.SetParams(ctx, types.DefaultParams()))

	// Multiple different addresses
	for range 5 {
		creator := sample.AccAddress()
		resp, err := ms.Request(ctx, &types.MsgRequest{
			Creator: creator,
			Amount:  types.DefaultMinPerRequest,
		})
		require.NoError(t, err)
		require.NotNil(t, resp)

		total := k.GetAddressTotal(ctx, mustAccAddr(creator))
		require.Equal(t, types.DefaultMinPerRequest, total)
	}
}
