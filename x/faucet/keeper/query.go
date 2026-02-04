package keeper

import (
	"context"
	"testchain/x/faucet/types"

	"github.com/cosmos/cosmos-sdk/runtime"
	sdk "github.com/cosmos/cosmos-sdk/types"

	storetypes "cosmossdk.io/store/types"
)

var _ types.QueryServer = Keeper{}

func (k Keeper) GetRequestCount(ctx context.Context, address sdk.AccAddress) uint64 {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	bz := store.Get(types.RequestCountKey(address))
	if bz == nil {
		return 0
	}
	return sdk.BigEndianToUint64(bz)
}

func (k Keeper) SetRequestCount(ctx context.Context, address sdk.AccAddress, count uint64) {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store.Set(types.RequestCountKey(address), sdk.Uint64ToBigEndian(count))
}

func (k Keeper) GetAddressTotal(ctx context.Context, address sdk.AccAddress) uint64 {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	bz := store.Get(types.AddressTotalKey(address))
	if bz == nil {
		return 0
	}
	return sdk.BigEndianToUint64(bz)
}

func (k Keeper) SetAddressTotal(ctx context.Context, address sdk.AccAddress, total uint64) {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store.Set(types.AddressTotalKey(address), sdk.Uint64ToBigEndian(total))
}

func (k Keeper) AppendRequest(ctx context.Context, address sdk.AccAddress, amount uint64, height int64) error {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	count := k.GetRequestCount(ctx, address)
	record := types.FaucetRequest{
		Amount: amount,
		Height: height,
	}
	bz, err := k.cdc.Marshal(&record)
	if err != nil {
		return err
	}
	store.Set(types.RequestRecordKey(address, count), bz)
	k.SetRequestCount(ctx, address, count+1)
	return nil
}

func (k Keeper) GetRequestsByAddress(ctx context.Context, address sdk.AccAddress) ([]types.FaucetRequest, error) {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	prefix := types.RequestRecordPrefix(address)
	iterator := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	defer iterator.Close()

	requests := make([]types.FaucetRequest, 0)
	for ; iterator.Valid(); iterator.Next() {
		var record types.FaucetRequest
		if err := k.cdc.Unmarshal(iterator.Value(), &record); err != nil {
			return nil, err
		}
		requests = append(requests, record)
	}
	return requests, nil
}

// GetAddressRequests returns all faucet requests for an address (alias for GetRequestsByAddress).
func (k Keeper) GetAddressRequests(ctx context.Context, address sdk.AccAddress) []types.FaucetRequest {
	requests, _ := k.GetRequestsByAddress(ctx, address)
	return requests
}

// IterateAllAddressRequests iterates over all address requests.
// The callback receives the address, its requests, and total amount.
// Return true from the callback to stop iteration.
func (k Keeper) IterateAllAddressRequests(ctx context.Context, cb func(address sdk.AccAddress, requests []types.FaucetRequest, total uint64) bool) {
	store := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))

	// Iterate over all totals to find all addresses
	iterator := store.Iterator(types.AddressTotalKeyPrefix, storetypes.PrefixEndBytes(types.AddressTotalKeyPrefix))
	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		// Extract address from key (key = prefix + address bytes)
		addrBytes := iterator.Key()[len(types.AddressTotalKeyPrefix):]
		address := sdk.AccAddress(addrBytes)

		total := sdk.BigEndianToUint64(iterator.Value())
		requests := k.GetAddressRequests(ctx, address)

		if cb(address, requests, total) {
			break
		}
	}
}
