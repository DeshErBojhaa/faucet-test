package keeper

import (
	"context"
	"strconv"

	"testchain/x/faucet/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

func (k msgServer) Request(goCtx context.Context, msg *types.MsgRequest) (*types.MsgRequestResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(types.ErrEmptyRequest, "empty request")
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

	// Validate amount against maxPerRequest
	if msg.Amount > params.MaxPerRequest {
		return nil, errorsmod.Wrapf(types.ErrMaxPerRequest, "requested %d, max per request %d", msg.Amount, params.MaxPerRequest)
	}

	creator, _ := sdk.AccAddressFromBech32(msg.Creator)
	// Check against maxPerAddress with overflow protection

	total := k.GetAddressTotal(ctx, creator) + msg.Amount
	if total > params.MaxPerAddress {
		return nil, errorsmod.Wrapf(types.ErrMaxPerAddress, "requested total %d, max per address %d", total, params.MaxPerAddress)
	}

	denom, err := k.stakingKeeper.BondDenom(ctx)
	if err != nil {
		return nil, err
	}

	// Check faucet has sufficient funds
	amountCoin := sdk.NewInt64Coin(denom, int64(msg.Amount))
	moduleAddr := authtypes.NewModuleAddress(types.ModuleName)
	spendable := k.bankKeeper.SpendableCoins(ctx, moduleAddr)
	if spendable.AmountOf(denom).LT(amountCoin.Amount) {
		return nil, errorsmod.Wrap(types.ErrInsufficientFunds, "faucet balance is insufficient")
	}

	if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, creator, sdk.NewCoins(amountCoin)); err != nil {
		return nil, err
	}

	// stoer the amount sent
	if err := k.AppendRequest(ctx, creator, msg.Amount, ctx.BlockHeight()); err != nil {
		return nil, err
	}

	k.SetAddressTotal(ctx, creator, total)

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
