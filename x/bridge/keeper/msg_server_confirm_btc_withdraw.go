package keeper

import (
	"context"
	"fmt"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"twilight-project/nyks/x/bridge/types"
)

func (k msgServer) ConfirmBtcWithdraw(goCtx context.Context, msg *types.MsgConfirmBtcWithdraw) (*types.MsgConfirmBtcWithdrawResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	valAddr, err := k.NyksKeeper.CheckJudgeValidatorInSet(ctx, msg.JudgeAddress)
	if err != nil {
		return nil, types.ErrJudgeValidatorNotFound.Wrapf("judge validation failed: %s", err)
	}

	any, err := codectypes.NewAnyWithValue(msg)
	if err != nil {
		return nil, fmt.Errorf("could not check Any value: %w", err)
	}

	err = k.NyksKeeper.ClaimHandlerCommon(ctx, any, valAddr, msg)
	if err != nil {
		return nil, err
	}

	return &types.MsgConfirmBtcWithdrawResponse{}, nil
}
