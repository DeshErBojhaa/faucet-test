package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgRequest{}

func NewMsgRequest(creator string, amount uint64) *MsgRequest {
	return &MsgRequest{
		Creator: creator,
		Amount:  amount,
	}
}

func (msg *MsgRequest) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Creator); err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
	}

	if msg.Amount < DefaultMinPerRequest {
		return errorsmod.Wrapf(ErrMinPerRequest, "requested %d, min per request %d", msg.Amount, DefaultMinPerRequest)
	}

	return nil
}
