package types

import sdk "github.com/cosmos/cosmos-sdk/types"

const (
	// ModuleName defines the module name
	ModuleName = "faucet"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// MemStoreKey defines the in-memory store key
	MemStoreKey = "mem_faucet"
)

var (
	ParamsKey             = []byte("p_faucet")
	RequestKeyPrefix      = []byte{0x01}
	RequestCountKeyPrefix = []byte{0x02}
	AddressTotalKeyPrefix = []byte{0x03}
)

// RequestRecordKey returns the store key for a request record.
func RequestRecordKey(address sdk.AccAddress, index uint64) []byte {
	key := make([]byte, 0, len(RequestKeyPrefix)+len(address.Bytes())+8)
	key = append(key, RequestKeyPrefix...)
	key = append(key, address.Bytes()...)
	key = append(key, sdk.Uint64ToBigEndian(index)...)
	return key
}

// RequestRecordPrefix returns the prefix used to iterate requests for an address.
func RequestRecordPrefix(address sdk.AccAddress) []byte {
	key := make([]byte, 0, len(RequestKeyPrefix)+len(address.Bytes()))
	key = append(key, RequestKeyPrefix...)
	key = append(key, address.Bytes()...)
	return key
}

// RequestCountKey returns the store key for the request count of an address.
func RequestCountKey(address sdk.AccAddress) []byte {
	key := make([]byte, 0, len(RequestCountKeyPrefix)+len(address.Bytes()))
	key = append(key, RequestCountKeyPrefix...)
	key = append(key, address.Bytes()...)
	return key
}

// AddressTotalKey returns the store key for total requested amount by an address.
func AddressTotalKey(address sdk.AccAddress) []byte {
	key := make([]byte, 0, len(AddressTotalKeyPrefix)+len(address.Bytes()))
	key = append(key, AddressTotalKeyPrefix...)
	key = append(key, address.Bytes()...)
	return key
}

func KeyPrefix(p string) []byte {
	return []byte(p)
}
