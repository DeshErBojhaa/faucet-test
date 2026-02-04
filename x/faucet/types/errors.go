package types

// DONTCOVER

import (
	sdkerrors "cosmossdk.io/errors"
)

// x/faucet module sentinel errors
var (
	ErrInvalidSigner     = sdkerrors.Register(ModuleName, 1100, "expected gov account as only signer for proposal message")
	ErrFaucetNotRunning  = sdkerrors.Register(ModuleName, 1101, "faucet is not running")
	ErrInvalidAmount     = sdkerrors.Register(ModuleName, 1102, "invalid request amount")
	ErrMaxPerRequest     = sdkerrors.Register(ModuleName, 1103, "amount exceeds max per request")
	ErrMaxPerAddress     = sdkerrors.Register(ModuleName, 1104, "amount would exceed max per address")
	ErrInsufficientFunds = sdkerrors.Register(ModuleName, 1105, "insufficient funds in faucet")
	ErrMinPerRequest     = sdkerrors.Register(ModuleName, 1106, "amount below min per request")
)
