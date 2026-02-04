package simulation

import (
	"math/rand"

	"testchain/x/faucet/keeper"
	"testchain/x/faucet/types"

	sdkmath "cosmossdk.io/math"

	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/cosmos-sdk/x/simulation"
)

func SimulateMsgRequest(
	txConfig client.TxConfig,
	ak types.AccountKeeper,
	bk types.BankKeeper,
	k keeper.Keeper,
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		msgType := sdk.MsgTypeURL(&types.MsgRequest{})
		params := k.GetParams(ctx)
		if !params.Running {
			return simtypes.NoOpMsg(types.ModuleName, msgType, "faucet not running"), nil, nil
		}

		simAccount, _ := simtypes.RandomAcc(r, accs)
		account := ak.GetAccount(ctx, simAccount.Address)
		if account == nil {
			return simtypes.NoOpMsg(types.ModuleName, msgType, "account not found"), nil, nil
		}

		total := k.GetAddressTotal(ctx, simAccount.Address)
		if total >= params.MaxPerAddress {
			return simtypes.NoOpMsg(types.ModuleName, msgType, "max per address reached"), nil, nil
		}

		maxAllowed := params.MaxPerRequest
		remaining := params.MaxPerAddress - total
		if remaining < maxAllowed {
			maxAllowed = remaining
		}

		if maxAllowed < types.DefaultMinPerRequest {
			return simtypes.NoOpMsg(types.ModuleName, msgType, "insufficient allowance"), nil, nil
		}

		amount := maxAllowed
		if maxAllowed > types.DefaultMinPerRequest {
			delta := maxAllowed - types.DefaultMinPerRequest + 1
			amount = types.DefaultMinPerRequest + uint64(r.Int63n(int64(delta)))
		}

		denom, err := k.BondDenom(ctx)
		if err != nil {
			return simtypes.NoOpMsg(types.ModuleName, msgType, "bond denom lookup failed"), nil, err
		}

		moduleAddr := authtypes.NewModuleAddress(types.ModuleName)
		spendable := bk.SpendableCoins(ctx, moduleAddr)
		if spendable.AmountOf(denom).LT(sdkmath.NewIntFromUint64(amount)) {
			return simtypes.NoOpMsg(types.ModuleName, msgType, "faucet balance is insufficient"), nil, nil
		}

		msg := types.NewMsgRequest(simAccount.Address.String(), amount)

		txCtx := simulation.OperationInput{
			R:               r,
			App:             app,
			TxGen:           txConfig,
			Cdc:             nil,
			Msg:             msg,
			Context:         ctx,
			SimAccount:      simAccount,
			AccountKeeper:   ak,
			Bankkeeper:      bk,
			ModuleName:      types.ModuleName,
			CoinsSpentInMsg: sdk.NewCoins(),
		}

		return simulation.GenAndDeliverTxWithRandFees(txCtx)
	}
}
