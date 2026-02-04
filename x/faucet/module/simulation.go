package faucet

import (
	"math/rand"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"testchain/testutil/sample"
	faucetsimulation "testchain/x/faucet/simulation"
	faucettypes "testchain/x/faucet/types"
)

// avoid unused import issue
var (
	_ = faucetsimulation.FindAccount
	_ = rand.Rand{}
	_ = sample.AccAddress
	_ = sdk.AccAddress{}
	_ = simulation.MsgEntryKind
)

const (
	opWeightMsgRequest = "op_weight_msg_request"
	// TODO: Determine the simulation weight value
	defaultWeightMsgRequest int = 100

	// this line is used by starport scaffolding # simapp/module/const
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	faucetGenesis := faucettypes.GenesisState{
		Params: faucettypes.DefaultParams(),
		// this line is used by starport scaffolding # simapp/module/genesisState
	}
	simState.GenState[faucettypes.ModuleName] = simState.Cdc.MustMarshalJSON(&faucetGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)

	var weightMsgRequest int
	simState.AppParams.GetOrGenerate(opWeightMsgRequest, &weightMsgRequest, nil,
		func(_ *rand.Rand) {
			weightMsgRequest = defaultWeightMsgRequest
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgRequest,
		faucetsimulation.SimulateMsgRequest(simState.TxConfig, am.accountKeeper, am.bankKeeper, am.keeper),
	))

	// this line is used by starport scaffolding # simapp/module/operation

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{
		simulation.NewWeightedProposalMsg(
			opWeightMsgRequest,
			defaultWeightMsgRequest,
			func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
				return &faucettypes.MsgUpdateParams{
					Authority: authtypes.NewModuleAddress(govtypes.ModuleName).String(),
					Params:    faucettypes.DefaultParams(),
				}
			},
		),
		// this line is used by starport scaffolding # simapp/module/OpMsg
	}
}
