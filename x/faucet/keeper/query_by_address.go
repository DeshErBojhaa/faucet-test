package keeper

import (
	"context"

	"testchain/x/faucet/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) ByAddress(goCtx context.Context, req *types.QueryByAddressRequest) (*types.QueryByAddressResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	address, err := sdk.AccAddressFromBech32(req.Address)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid address")
	}

	requests := k.GetAddressRequests(ctx, address)
	total := k.GetAddressTotal(ctx, address)

	return &types.QueryByAddressResponse{
		Requests: requests,
		Total:    total,
	}, nil
}
