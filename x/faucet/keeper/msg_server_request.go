package keeper

import (
	"context"
	"strconv"

	"testchain/x/faucet/types"

	errorsmod "cosmossdk.io/errors"
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

func (k msgServer) Request(goCtx context.Context, msg *types.MsgRequest) (*types.MsgRequestResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(types.ErrInvalidAmount, "empty request")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	// Check if faucet is running
	params := k.GetParams(ctx)
	if !params.Running {
		return nil, types.ErrFaucetNotRunning
	}

	creator, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}

	// Validate amount against min per request
	if msg.Amount < types.DefaultMinPerRequest {
		return nil, errorsmod.Wrapf(types.ErrMinPerRequest, "requested %d, min per request %d", msg.Amount, types.DefaultMinPerRequest)
	}

	// Validate amount against maxPerRequest
	if msg.Amount > params.MaxPerRequest {
		return nil, errorsmod.Wrapf(types.ErrMaxPerRequest, "requested %d, max per request %d", msg.Amount, params.MaxPerRequest)
	}

	// Check against maxPerAddress with overflow protection
	total := k.GetAddressTotal(ctx, creator)
	if msg.Amount > ^uint64(0)-total {
		return nil, errorsmod.Wrap(types.ErrMaxPerAddress, "total requested amount overflow")
	}
	newTotal := total + msg.Amount
	if newTotal > params.MaxPerAddress {
		return nil, errorsmod.Wrapf(types.ErrMaxPerAddress, "requested total %d, max per address %d", newTotal, params.MaxPerAddress)
	}

	// Get bond denom
	denom, err := k.stakingKeeper.BondDenom(ctx)
	if err != nil {
		return nil, err
	}

	// Check faucet has sufficient funds
	amountCoin := sdk.NewCoin(denom, math.NewIntFromUint64(msg.Amount))
	moduleAddr := authtypes.NewModuleAddress(types.ModuleName)
	spendable := k.bankKeeper.SpendableCoins(ctx, moduleAddr)
	if spendable.AmountOf(denom).LT(amountCoin.Amount) {
		return nil, errorsmod.Wrap(types.ErrInsufficientFunds, "faucet balance is insufficient")
	}

	// Transfer coins from module to requester
	if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, creator, sdk.NewCoins(amountCoin)); err != nil {
		return nil, err
	}

	// Record the request
	if err := k.AppendRequest(ctx, creator, msg.Amount, ctx.BlockHeight()); err != nil {
		return nil, err
	}
	k.SetAddressTotal(ctx, creator, newTotal)

	// Emit event
	ctx.EventManager().EmitEvent(
		sdk.NewEvent(
			types.EventTypeFaucetRequest,
			sdk.NewAttribute(types.AttributeKeyAddress, msg.Creator),
			sdk.NewAttribute(types.AttributeKeyAmount, amountCoin.String()),
			sdk.NewAttribute(types.AttributeKeyHeight, strconv.FormatInt(ctx.BlockHeight(), 10)),
		),
	)

	return &types.MsgRequestResponse{}, nil
}
