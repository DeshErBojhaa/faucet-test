package app_test

import (
	"testing"

	"cosmossdk.io/log"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/server"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	simcli "github.com/cosmos/cosmos-sdk/x/simulation/client/cli"
	"github.com/stretchr/testify/require"

	"testchain/app"
	faucetmodule "testchain/x/faucet/module"
)

func TestSimulationManagerIncludesFaucetModule(t *testing.T) {
	appOptions := make(simtestutil.AppOptionsMap, 0)
	appOptions[flags.FlagHome] = app.DefaultNodeHome
	appOptions[server.FlagInvCheckPeriod] = simcli.FlagPeriodValue

	bApp, err := app.New(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		nil,
		true,
		appOptions,
		baseapp.SetChainID("testchain-simapp"),
	)
	require.NoError(t, err)

	found := false
	for _, module := range bApp.SimulationManager().Modules {
		if _, ok := module.(faucetmodule.AppModule); ok {
			found = true
			break
		}
	}

	require.True(t, found, "faucet module not registered with simulation manager")
}
