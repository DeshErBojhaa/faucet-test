package keeper

import (
	"context"

	"testchain/x/faucet/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k Keeper) ByAddress(goCtx context.Context, req *types.QueryByAddressRequest) (*types.QueryByAddressResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(types.ErrEmptyRequest, "empty request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	address, err := sdk.AccAddressFromBech32(req.Address)
	if err != nil {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}

	requests := k.GetAddressRequests(ctx, address)
	total := k.GetAddressTotal(ctx, address)

	return &types.QueryByAddressResponse{
		Requests: requests,
		Total:    total,
	}, nil
}
