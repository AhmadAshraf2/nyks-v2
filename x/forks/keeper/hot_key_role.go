package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"twilight-project/nyks/x/forks/types"
)

type HotKeyRole string

const (
	RoleOrchestrator HotKeyRole = "orchestrator"
	RoleBtcSigner    HotKeyRole = "btc_signer"
	RoleJudge        HotKeyRole = "judge"
	RoleRelayer      HotKeyRole = "relayer"
	RoleNone         HotKeyRole = ""
)

func (k Keeper) GetHotKeyRole(ctx sdk.Context, addr sdk.AccAddress) (HotKeyRole, bool) {
	store := k.KVStore(ctx)

	if bz := store.Get(types.GetOrchestratorAddressKey(addr)); bz != nil {
		return RoleOrchestrator, true
	}
	if bz := store.Get(types.GetBtcSignerAddressKey(addr)); bz != nil {
		return RoleBtcSigner, true
	}
	if bz := store.Get(types.GetJudgeAddressKey(addr)); bz != nil {
		return RoleJudge, true
	}
	if bz := store.Get(types.GetRelayerAddressKey(addr)); bz != nil {
		return RoleRelayer, true
	}
	return RoleNone, false
}
