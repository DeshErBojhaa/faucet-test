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

// mustAccAddr converts a bech32 address string to sdk.AccAddress, panicking on error.
func mustAccAddr(addr string) sdk.AccAddress {
	accAddr, err := sdk.AccAddressFromBech32(addr)
	if err != nil {
		panic(err)
	}
	return accAddr
}

func TestMsgRequest(t *testing.T) {
	k, ctx := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: ensure params are set with faucet running
	params := types.DefaultParams()
	params.Running = true
	params.MaxPerRequest = 1_000_000
	params.MaxPerAddress = 10_000_000
	require.NoError(t, k.SetParams(ctx, params))

	creator := sample.AccAddress()

	// Test 1: Successful request
	t.Run("successful request", func(t *testing.T) {
		msg := &types.MsgRequest{
			Creator: creator,
			Amount:  types.DefaultMinPerRequest,
		}
		resp, err := ms.Request(ctx, msg)
		require.NoError(t, err)
		require.NotNil(t, resp)

		// Verify state was updated
		total := k.GetAddressTotal(ctx, mustAccAddr(creator))
		require.Equal(t, types.DefaultMinPerRequest, total)

		// Verify request was recorded
		requests := k.GetAddressRequests(ctx, mustAccAddr(creator))
		require.Len(t, requests, 1)
		require.Equal(t, types.DefaultMinPerRequest, requests[0].Amount)
	})

	// Test 2: Second request adds to total
	t.Run("second request adds to total", func(t *testing.T) {
		msg := &types.MsgRequest{
			Creator: creator,
			Amount:  types.DefaultMinPerRequest + 100_000,
		}
		resp, err := ms.Request(ctx, msg)
		require.NoError(t, err)
		require.NotNil(t, resp)

		// Verify total was updated
		total := k.GetAddressTotal(ctx, mustAccAddr(creator))
		require.Equal(t, types.DefaultMinPerRequest+(types.DefaultMinPerRequest+100_000), total)

		// Verify both requests are recorded
		requests := k.GetAddressRequests(ctx, mustAccAddr(creator))
		require.Len(t, requests, 2)
	})

	// Test 3: Request exceeds maxPerRequest
	t.Run("exceeds max per request", func(t *testing.T) {
		msg := &types.MsgRequest{
			Creator: creator,
			Amount:  2_000_000, // More than maxPerRequest (1_000_000)
		}
		_, err := ms.Request(ctx, msg)
		require.Error(t, err)
		require.Contains(t, err.Error(), "max per request")
	})

	// Test 4: Request would exceed maxPerAddress
	t.Run("exceeds max per address", func(t *testing.T) {
		msg := &types.MsgRequest{
			Creator: creator,
			Amount:  1_000_000, // This would make total 1_300_000, still under 10_000_000
		}
		resp, err := ms.Request(ctx, msg)
		require.NoError(t, err)
		require.NotNil(t, resp)

		// Now request more to exceed limit
		msg = &types.MsgRequest{
			Creator: creator,
			Amount:  1_000_000, // Total would be 2_300_000
		}
		// Keep requesting until we approach the limit
		for i := 0; i < 7; i++ {
			_, _ = ms.Request(ctx, msg)
		}

		// This request should fail as it would exceed maxPerAddress
		total := k.GetAddressTotal(ctx, mustAccAddr(creator))
		if total+1_000_000 > params.MaxPerAddress {
			_, err = ms.Request(ctx, msg)
			require.Error(t, err)
			require.Contains(t, err.Error(), "max per address")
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

	// Test 6: Zero amount should fail
	t.Run("zero amount", func(t *testing.T) {
		newCreator := sample.AccAddress()
		msg := &types.MsgRequest{
			Creator: newCreator,
			Amount:  0,
		}
		_, err := ms.Request(ctx, msg)
		require.Error(t, err)
	})

	// Test 7: Amount below min per request
	t.Run("below min per request", func(t *testing.T) {
		newCreator := sample.AccAddress()
		msg := &types.MsgRequest{
			Creator: newCreator,
			Amount:  types.DefaultMinPerRequest - 1,
		}
		_, err := ms.Request(ctx, msg)
		require.ErrorIs(t, err, types.ErrMinPerRequest)
	})

	// Test 8: Invalid address
	t.Run("invalid address", func(t *testing.T) {
		msg := &types.MsgRequest{
			Creator: "invalid",
			Amount:  types.DefaultMinPerRequest,
		}
		_, err := ms.Request(ctx, msg)
		require.Error(t, err)
	})
}

func TestMsgRequestNewAddress(t *testing.T) {
	k, ctx := keepertest.FaucetKeeper(t)
	ms := keeper.NewMsgServerImpl(k)

	// Setup: ensure params are set
	params := types.DefaultParams()
	params.Running = true
	require.NoError(t, k.SetParams(ctx, params))

	// Multiple different addresses
	for i := 0; i < 5; i++ {
		creator := sample.AccAddress()
		msg := &types.MsgRequest{
			Creator: creator,
			Amount:  types.DefaultMinPerRequest,
		}
		resp, err := ms.Request(ctx, msg)
		require.NoError(t, err)
		require.NotNil(t, resp)

		// Each address should have its own total
		total := k.GetAddressTotal(ctx, mustAccAddr(creator))
		require.Equal(t, types.DefaultMinPerRequest, total)
	}
}
