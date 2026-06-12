package keeper

import (
	"context"
	"strconv"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"twilight-project/nyks/x/bridge/types"
)

func (k msgServer) BootstrapFragment(goCtx context.Context, msg *types.MsgBootstrapFragment) (*types.MsgBootstrapFragmentResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	valAddr, err := sdk.ValAddressFromBech32(msg.ValidatorAddress)
	if err != nil {
		return nil, types.ErrInvalid.Wrap("invalid validator address")
	}

	_, err = k.StakingKeeper.GetValidator(ctx, valAddr)
	if err != nil {
		return nil, types.ErrInvalid.Wrap("validator not found")
	}

	// Look up the validator's registered judge address from centralized delegate keys
	delegateKeys, found := k.NyksKeeper.GetDelegateAddressesByValidator(ctx, valAddr)
	if !found || delegateKeys.JudgeAddress == "" {
		return nil, types.ErrInvalid.Wrap("validator has no registered judge address; call SetDelegateAddresses first")
	}

	judgeAddr, err := sdk.AccAddressFromBech32(delegateKeys.JudgeAddress)
	if err != nil {
		return nil, types.ErrInvalid.Wrap("stored judge address is invalid")
	}

	fragmentId, err := k.VoltKeeper.RegisterNewFragment(ctx, judgeAddr, msg.Threshold, msg.SignerApplicationFee, msg.NumOfSigners, msg.FragmentFeeBips, msg.ArbitraryData)
	if err != nil {
		return nil, err
	}

	ctx.EventManager().EmitTypedEvent(
		&types.EventBootstrapFragmentAddress{
			Message:          "MsgBootstrapFragment",
			JudgeAddress:     judgeAddr.String(),
			FragmentId:       fragmentId,
			ValidatorAddress: valAddr.String(),
		},
	)

	return &types.MsgBootstrapFragmentResponse{FragmentId: strconv.FormatUint(fragmentId, 10), JudgeAddress: judgeAddr.String()}, nil
}
