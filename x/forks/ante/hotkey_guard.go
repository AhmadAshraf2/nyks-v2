package ante

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"

	forkskeeper "twilight-project/nyks/x/forks/keeper"
)

type HotKeyRoleKeeper interface {
	GetHotKeyRole(ctx sdk.Context, addr sdk.AccAddress) (forkskeeper.HotKeyRole, bool)
}

// allRoleRestrictedMsgs maps each role-restricted message type URL to the role that owns it.
// Messages NOT in this map are unrestricted and can be sent by any address.
var allRoleRestrictedMsgs = map[string]forkskeeper.HotKeyRole{
	// Orchestrator
	"/twilightproject.nyks.forks.MsgSeenBtcChainTip":            forkskeeper.RoleOrchestrator,
	"/twilightproject.nyks.bridge.MsgConfirmBtcDeposit":         forkskeeper.RoleOrchestrator,
	"/twilightproject.nyks.bridge.MsgSweepProposal":             forkskeeper.RoleOrchestrator,
	// BTC Signer
	"/twilightproject.nyks.bridge.MsgSignRefund":                forkskeeper.RoleBtcSigner,
	"/twilightproject.nyks.bridge.MsgSignSweep":                 forkskeeper.RoleBtcSigner,
	// Judge
	"/twilightproject.nyks.bridge.MsgProposeSweepAddress":       forkskeeper.RoleJudge,
	"/twilightproject.nyks.bridge.MsgRegisterReserveAddress":    forkskeeper.RoleJudge,
	"/twilightproject.nyks.bridge.MsgConfirmBtcWithdraw":        forkskeeper.RoleJudge,
	"/twilightproject.nyks.bridge.MsgProposeRefundHash":         forkskeeper.RoleJudge,
	"/twilightproject.nyks.bridge.MsgUnsignedTxSweep":           forkskeeper.RoleJudge,
	"/twilightproject.nyks.bridge.MsgUnsignedTxRefund":          forkskeeper.RoleJudge,
	"/twilightproject.nyks.bridge.MsgBroadcastTxSweep":          forkskeeper.RoleJudge,
	"/twilightproject.nyks.bridge.MsgBroadcastTxRefund":         forkskeeper.RoleJudge,
}

type HotKeyRoleGuardDecorator struct {
	fk HotKeyRoleKeeper
}

func NewHotKeyRoleGuardDecorator(fk HotKeyRoleKeeper) HotKeyRoleGuardDecorator {
	return HotKeyRoleGuardDecorator{fk: fk}
}

func (d HotKeyRoleGuardDecorator) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	sigTx, ok := tx.(authsigning.SigVerifiableTx)
	if !ok {
		return next(ctx, tx, simulate)
	}

	signers, err := sigTx.GetSigners()
	if err != nil {
		return ctx, err
	}

	msgs := tx.GetMsgs()

	for _, signerBytes := range signers {
		signer := sdk.AccAddress(signerBytes)
		role, isHotKey := d.fk.GetHotKeyRole(ctx, signer)
		if !isHotKey {
			continue
		}

		for _, msg := range msgs {
			typeURL := sdk.MsgTypeURL(msg)
			restrictedTo, isRestricted := allRoleRestrictedMsgs[typeURL]
			if !isRestricted {
				continue
			}
			if restrictedTo != role {
				return ctx, sdkerrors.ErrUnauthorized.Wrapf(
					"hot key %s (role: %s) cannot send %s (restricted to role: %s)",
					signer.String(), role, typeURL, restrictedTo,
				)
			}
		}
	}

	return next(ctx, tx, simulate)
}
