package keeper

import (
	"context"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"twilight-project/nyks/x/volt/types"
)

func (k msgServer) AcceptSigners(goCtx context.Context, msg *types.MsgAcceptSigners) (*types.MsgAcceptSignersResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	valAddr, err := sdk.ValAddressFromBech32(msg.ValidatorAddress)
	if err != nil {
		return nil, types.ErrInvalid.Wrap("invalid validator address")
	}

	delegateKeys, found := k.Keeper.NyksKeeper.GetDelegateAddressesByValidator(ctx, valAddr)
	if !found || delegateKeys.JudgeAddress == "" {
		return nil, types.ErrInvalid.Wrap("validator has no registered judge address; call SetDelegateAddresses first")
	}

	fragment, found := k.Keeper.GetFragment(ctx, msg.FragmentId)
	if !found {
		return nil, types.ErrFragmentNotFound.Wrapf("fragment %d not found", msg.FragmentId)
	}

	if fragment.JudgeAddress != delegateKeys.JudgeAddress {
		return nil, types.ErrJudgeMismatch.Wrapf("validator's judge %s does not own fragment %d (judge: %s)", delegateKeys.JudgeAddress, msg.FragmentId, fragment.JudgeAddress)
	}

	for _, applicationId := range msg.SignerApplicationIds {
		if len(fragment.Signers) >= int(types.MaxSignersPerFragment) {
			return nil, types.ErrMaxSignersReached.Wrapf("A fragment can not have more than %d signers", types.MaxSignersPerFragment)
		}

		application, found := k.Keeper.GetSignerApplication(ctx, msg.FragmentId, applicationId)
		if !found {
			return nil, types.ErrApplicationNotFound.Wrapf("signer application %d not found", applicationId)
		}

		exists := k.GetExistingSignerInFragments(ctx, application.SignerAddress)
		if exists {
			return nil, types.ErrSignerAlreadyExists.Wrapf("signer %s already exists in one of the fragments", application.SignerAddress)
		}

		newSigner := &types.FragmentSigners{
			FragmentID:           msg.FragmentId,
			SignerAddress:        application.SignerAddress,
			SignerStatus:         true,
			SignerBtcPublicKey:   application.BtcPubKey,
			SignerApplicationFee: application.ApplicationFee,
			SignerFeeBips:        application.FeeBips,
		}

		fragment.Signers = append(fragment.Signers, newSigner)

		err := k.ReturnSignerApplicationFee(ctx, application.SignerAddress, application.ApplicationFee)
		if err != nil {
			return nil, types.ErrCouldNotReturnSignerApplicationFee.Wrap(fmt.Sprint(application.SignerAddress))
		}
	}

	if len(fragment.Signers) == int(types.MaxSignersPerFragment) {
		fragment.FragmentStatus = true
	}

	err = k.Keeper.SetFragment(ctx, fragment)
	if err != nil {
		return nil, types.ErrCouldNotSetFragment.Wrap(fmt.Sprint(msg.FragmentId))
	}

	ctx.EventManager().EmitTypedEvent(
		&types.EventAcceptSigners{
			Message:      "MsgAcceptSigners",
			FragmentId:   msg.FragmentId,
			JudgeAddress: delegateKeys.JudgeAddress,
		},
	)
	return &types.MsgAcceptSignersResponse{}, nil
}
