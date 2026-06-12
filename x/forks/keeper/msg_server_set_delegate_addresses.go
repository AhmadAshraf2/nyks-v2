package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	"twilight-project/nyks/x/forks/types"
)

func (k msgServer) SetDelegateAddresses(goCtx context.Context, msg *types.MsgSetDelegateAddresses) (*types.MsgSetDelegateAddressesResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	val, err := sdk.ValAddressFromBech32(msg.ValidatorAddress)
	if err != nil {
		return nil, types.ErrInvalid.Wrap(err.Error())
	}

	_, err = k.StakingKeeper.GetValidator(ctx, val)
	if err != nil {
		return nil, stakingtypes.ErrNoValidatorFound.Wrap(val.String())
	}

	// Validate and check uniqueness for each non-empty hot key address
	hotKeys := []struct {
		addr string
		name string
	}{
		{msg.BtcOracleAddress, "btc oracle"},
		{msg.BtcSignerAddress, "btc signer"},
		{msg.JudgeAddress, "judge"},
		{msg.ZkOracleAddress, "zk oracle"},
	}

	for _, hk := range hotKeys {
		if hk.addr == "" {
			continue
		}
		accAddr, err := sdk.AccAddressFromBech32(hk.addr)
		if err != nil {
			return nil, types.ErrInvalid.Wrapf("%s address is not in valid format", hk.name)
		}
		if k.isHotKeyTakenByOther(ctx, accAddr, val) {
			return nil, types.ErrDuplicateHotKey.Wrapf("%s address is already registered to a different validator", hk.name)
		}
	}

	err = k.Keeper.SetDelegateAddresses(ctx, msg)
	if err != nil {
		return nil, err
	}

	ctx.EventManager().EmitTypedEvent(
		&types.EventSetDelegateAddresses{
			Message: "MsgSetDelegateAddresses",
			Address: msg.ValidatorAddress,
		},
	)

	return &types.MsgSetDelegateAddressesResponse{}, nil
}
