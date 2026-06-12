package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"twilight-project/nyks/x/forks/types"
)

// InitGenesis initializes the module's state from a provided genesis state.
func (k Keeper) InitGenesis(ctx context.Context, genState types.GenesisState) error {
	if err := k.Params.Set(ctx, genState.Params); err != nil {
		return err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	for i := range genState.DelegateAddresses {
		msg := genState.DelegateAddresses[i]
		if err := k.SetDelegateAddresses(sdkCtx, &msg); err != nil {
			return err
		}
	}

	return nil
}

// ExportGenesis returns the module's exported genesis.
func (k Keeper) ExportGenesis(ctx context.Context) (*types.GenesisState, error) {
	var err error

	genesis := types.DefaultGenesis()
	genesis.Params, err = k.Params.Get(ctx)
	if err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	genesis.DelegateAddresses, err = k.GetAllDelegateAddresses(sdkCtx)
	if err != nil {
		return nil, err
	}

	return genesis, nil
}
