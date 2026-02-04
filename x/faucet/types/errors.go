package types

// DONTCOVER

import (
	sdkerrors "cosmossdk.io/errors"
)

// x/faucet module sentinel errors
var (
	ErrInvalidSigner     = sdkerrors.Register(ModuleName, 1100, "expected gov account as only signer for proposal message")
	ErrFaucetNotRunning  = sdkerrors.Register(ModuleName, 1101, "faucet is not running")
	ErrMaxPerRequest     = sdkerrors.Register(ModuleName, 1102, "amount exceeds max per request")
	ErrMaxPerAddress     = sdkerrors.Register(ModuleName, 1103, "amount would exceed max per address")
	ErrInsufficientFunds = sdkerrors.Register(ModuleName, 1104, "insufficient funds in faucet")
	ErrMinPerRequest     = sdkerrors.Register(ModuleName, 1105, "amount below min per request")
	ErrEmptyRequest      = sdkerrors.Register(ModuleName, 1106, "empty request")
)
