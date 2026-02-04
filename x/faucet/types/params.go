package types

import (
	"fmt"

	paramtypes "github.com/cosmos/cosmos-sdk/x/params/types"
)

var _ paramtypes.ParamSet = (*Params)(nil)

var (
	KeyMaxPerAddress            = []byte("MaxPerAddress")
	DefaultMaxPerAddress uint64 = 10_000_000 // 10stake
)

var (
	KeyMaxPerRequest            = []byte("MaxPerRequest")
	DefaultMaxPerRequest uint64 = 1_000_000 // 1stake
)

var (
	DefaultMinPerRequest uint64 = 500_000 // 0.5stake
)

var (
	KeyRunning          = []byte("Running")
	DefaultRunning bool = true
)

// ParamKeyTable the param key table for launch module
func ParamKeyTable() paramtypes.KeyTable {
	return paramtypes.NewKeyTable().RegisterParamSet(&Params{})
}

// NewParams creates a new Params instance
func NewParams(
	maxPerAddress uint64,
	maxPerRequest uint64,
	running bool,
) Params {
	return Params{
		MaxPerAddress: maxPerAddress,
		MaxPerRequest: maxPerRequest,
		Running:       running,
	}
}

// DefaultParams returns a default set of parameters
func DefaultParams() Params {
	return NewParams(
		DefaultMaxPerAddress,
		DefaultMaxPerRequest,
		DefaultRunning,
	)
}

// ParamSetPairs get the params.ParamSet
func (p *Params) ParamSetPairs() paramtypes.ParamSetPairs {
	return paramtypes.ParamSetPairs{
		paramtypes.NewParamSetPair(KeyMaxPerAddress, &p.MaxPerAddress, validateMaxPerAddress),
		paramtypes.NewParamSetPair(KeyMaxPerRequest, &p.MaxPerRequest, validateMaxPerRequest),
		paramtypes.NewParamSetPair(KeyRunning, &p.Running, validateRunning),
	}
}

// Validate validates the set of params
func (p Params) Validate() error {
	if err := validateMaxPerAddress(p.MaxPerAddress); err != nil {
		return err
	}

	if err := validateMaxPerRequest(p.MaxPerRequest); err != nil {
		return err
	}

	if err := validateRunning(p.Running); err != nil {
		return err
	}

	if p.MaxPerRequest > p.MaxPerAddress {
		return fmt.Errorf("max per request cannot exceed max per address")
	}

	return nil
}

// validateMaxPerAddress validates the MaxPerAddress param
func validateMaxPerAddress(v interface{}) error {
	maxPerAddress, ok := v.(uint64)
	if !ok {
		return fmt.Errorf("invalid parameter type: %T", v)
	}

	if maxPerAddress == 0 {
		return fmt.Errorf("max per address must be positive")
	}

	return nil
}

// validateMaxPerRequest validates the MaxPerRequest param
func validateMaxPerRequest(v interface{}) error {
	maxPerRequest, ok := v.(uint64)
	if !ok {
		return fmt.Errorf("invalid parameter type: %T", v)
	}

	if maxPerRequest == 0 {
		return fmt.Errorf("max per request must be positive")
	}

	return nil
}

// validateRunning validates the Running param
func validateRunning(v interface{}) error {
	running, ok := v.(bool)
	if !ok {
		return fmt.Errorf("invalid parameter type: %T", v)
	}

	_ = running

	return nil
}
