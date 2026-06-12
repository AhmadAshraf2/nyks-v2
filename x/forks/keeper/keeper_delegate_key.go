package keeper

import (
	"context"
	"encoding/hex"
	"fmt"
	"sort"

	storetypes "cosmossdk.io/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	"twilight-project/nyks/x/forks/types"
)

func (k Keeper) SetDelegateAddresses(ctx sdk.Context, msg *types.MsgSetDelegateAddresses) error {
	val, err := sdk.ValAddressFromBech32(msg.ValidatorAddress)
	if err != nil {
		return fmt.Errorf("invalid validator address: %w", err)
	}

	store := k.KVStore(ctx)
	key := types.GetValidatorKey(val)

	// If updating, remove old reverse indexes first
	bz := store.Get(key)
	if bz != nil {
		var old types.MsgSetDelegateAddresses
		k.cdc.MustUnmarshal(bz, &old)
		k.deleteHotKeyIndexes(ctx, &old)
	}

	// Merge: on update, only overwrite non-empty fields
	if bz != nil {
		var existing types.MsgSetDelegateAddresses
		k.cdc.MustUnmarshal(bz, &existing)

		existing.BtcOracleAddress = msg.BtcOracleAddress
		if msg.BtcPublicKey != "" {
			existing.BtcPublicKey = msg.BtcPublicKey
		}
		if msg.ZkOracleAddress != "" {
			existing.ZkOracleAddress = msg.ZkOracleAddress
		}
		if msg.JudgeAddress != "" {
			existing.JudgeAddress = msg.JudgeAddress
		}
		if msg.BtcSignerAddress != "" {
			existing.BtcSignerAddress = msg.BtcSignerAddress
		}
		msg = &existing
	}

	store.Set(key, k.cdc.MustMarshal(msg))

	// Write reverse indexes for all non-empty hot key fields
	k.writeHotKeyIndexes(ctx, val, msg)

	return nil
}

func (k Keeper) deleteHotKeyIndexes(ctx sdk.Context, msg *types.MsgSetDelegateAddresses) {
	store := k.KVStore(ctx)
	if msg.BtcOracleAddress != "" {
		if addr, err := sdk.AccAddressFromBech32(msg.BtcOracleAddress); err == nil {
			store.Delete(types.GetOrchestratorAddressKey(addr))
		}
	}
	if msg.BtcSignerAddress != "" {
		if addr, err := sdk.AccAddressFromBech32(msg.BtcSignerAddress); err == nil {
			store.Delete(types.GetBtcSignerAddressKey(addr))
		}
	}
	if msg.JudgeAddress != "" {
		if addr, err := sdk.AccAddressFromBech32(msg.JudgeAddress); err == nil {
			store.Delete(types.GetJudgeAddressKey(addr))
		}
	}
	if msg.ZkOracleAddress != "" {
		if addr, err := sdk.AccAddressFromBech32(msg.ZkOracleAddress); err == nil {
			store.Delete(types.GetRelayerAddressKey(addr))
		}
	}
}

func (k Keeper) writeHotKeyIndexes(ctx sdk.Context, val sdk.ValAddress, msg *types.MsgSetDelegateAddresses) {
	store := k.KVStore(ctx)
	valBytes := val.Bytes()
	if msg.BtcOracleAddress != "" {
		if addr, err := sdk.AccAddressFromBech32(msg.BtcOracleAddress); err == nil {
			store.Set(types.GetOrchestratorAddressKey(addr), valBytes)
		}
	}
	if msg.BtcSignerAddress != "" {
		if addr, err := sdk.AccAddressFromBech32(msg.BtcSignerAddress); err == nil {
			store.Set(types.GetBtcSignerAddressKey(addr), valBytes)
		}
	}
	if msg.JudgeAddress != "" {
		if addr, err := sdk.AccAddressFromBech32(msg.JudgeAddress); err == nil {
			store.Set(types.GetJudgeAddressKey(addr), valBytes)
		}
	}
	if msg.ZkOracleAddress != "" {
		if addr, err := sdk.AccAddressFromBech32(msg.ZkOracleAddress); err == nil {
			store.Set(types.GetRelayerAddressKey(addr), valBytes)
		}
	}
}

// --- O(1) lookups by hot key type ---

func (k Keeper) getValidatorByHotKey(ctx sdk.Context, key []byte) (sdk.ValAddress, bool) {
	store := k.KVStore(ctx)
	bz := store.Get(key)
	if bz == nil {
		return nil, false
	}
	return sdk.ValAddress(bz), true
}

func (k Keeper) GetDelegateAddressesByValidator(ctx sdk.Context, val sdk.ValAddress) (*types.MsgSetDelegateAddresses, bool) {
	store := k.KVStore(ctx)
	bz := store.Get(types.GetValidatorKey(val))
	if bz == nil {
		return nil, false
	}
	var msg types.MsgSetDelegateAddresses
	k.cdc.MustUnmarshal(bz, &msg)
	return &msg, true
}

func (k Keeper) getDelegateAddressesByHotKey(ctx sdk.Context, indexKey []byte) (*types.MsgSetDelegateAddresses, bool) {
	val, found := k.getValidatorByHotKey(ctx, indexKey)
	if !found {
		return nil, false
	}
	return k.GetDelegateAddressesByValidator(ctx, val)
}

func (k Keeper) GetDelegateAddressesByOrchestrator(ctx sdk.Context, addr sdk.AccAddress) (*types.MsgSetDelegateAddresses, bool) {
	return k.getDelegateAddressesByHotKey(ctx, types.GetOrchestratorAddressKey(addr))
}

func (k Keeper) GetDelegateAddressesByBtcSigner(ctx sdk.Context, addr sdk.AccAddress) (*types.MsgSetDelegateAddresses, bool) {
	return k.getDelegateAddressesByHotKey(ctx, types.GetBtcSignerAddressKey(addr))
}

func (k Keeper) GetDelegateAddressesByJudge(ctx sdk.Context, addr sdk.AccAddress) (*types.MsgSetDelegateAddresses, bool) {
	return k.getDelegateAddressesByHotKey(ctx, types.GetJudgeAddressKey(addr))
}

func (k Keeper) GetDelegateAddressesByRelayer(ctx sdk.Context, addr sdk.AccAddress) (*types.MsgSetDelegateAddresses, bool) {
	return k.getDelegateAddressesByHotKey(ctx, types.GetRelayerAddressKey(addr))
}

// GetDelegateAddresses is the legacy O(n) lookup by orchestrator. Kept for backwards compatibility.
func (k Keeper) GetDelegateAddresses(ctx sdk.Context, orchestratorAddress sdk.AccAddress) (*types.MsgSetDelegateAddresses, bool) {
	return k.GetDelegateAddressesByOrchestrator(ctx, orchestratorAddress)
}

func (k Keeper) GetAllDelegateAddresses(ctx sdk.Context) ([]types.MsgSetDelegateAddresses, error) {
	store := k.KVStore(ctx)
	iterator := storetypes.KVStorePrefixIterator(store, types.KeyValidator)
	defer iterator.Close()

	var msgs []types.MsgSetDelegateAddresses
	for ; iterator.Valid(); iterator.Next() {
		var msg types.MsgSetDelegateAddresses
		k.cdc.MustUnmarshal(iterator.Value(), &msg)
		msgs = append(msgs, msg)
	}

	return msgs, nil
}

// --- Check*ValidatorInSet functions ---

func (k Keeper) checkHotKeyValidatorInSet(ctx sdk.Context, indexKey []byte, keyTypeName string) (sdk.ValAddress, error) {
	val, found := k.getValidatorByHotKey(ctx, indexKey)
	if !found {
		return nil, fmt.Errorf("%s not registered", keyTypeName)
	}

	validator, err := k.StakingKeeper.Validator(ctx, val)
	if err != nil || validator == nil {
		return nil, fmt.Errorf("validator not found for %s", keyTypeName)
	}
	if !validator.IsBonded() {
		return nil, sdkerrors.ErrInvalidRequest.Wrapf("validator not in active set for %s", keyTypeName)
	}

	return val, nil
}

func (k Keeper) CheckOrchestratorValidatorInSet(goCtx context.Context, orchestrator string) (sdk.ValAddress, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	accAddr, err := sdk.AccAddressFromBech32(orchestrator)
	if err != nil {
		return nil, fmt.Errorf("invalid orchestrator address: %w", err)
	}
	return k.checkHotKeyValidatorInSet(ctx, types.GetOrchestratorAddressKey(accAddr), "orchestrator")
}

func (k Keeper) CheckBtcSignerValidatorInSet(goCtx context.Context, signerAddress string) (sdk.ValAddress, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	accAddr, err := sdk.AccAddressFromBech32(signerAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid btc signer address: %w", err)
	}
	return k.checkHotKeyValidatorInSet(ctx, types.GetBtcSignerAddressKey(accAddr), "btc signer")
}

func (k Keeper) CheckJudgeValidatorInSet(goCtx context.Context, judgeAddress string) (sdk.ValAddress, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	accAddr, err := sdk.AccAddressFromBech32(judgeAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid judge address: %w", err)
	}
	return k.checkHotKeyValidatorInSet(ctx, types.GetJudgeAddressKey(accAddr), "judge")
}

func (k Keeper) CheckRelayerValidatorInSet(goCtx context.Context, relayerAddress string) (sdk.ValAddress, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	accAddr, err := sdk.AccAddressFromBech32(relayerAddress)
	if err != nil {
		return nil, fmt.Errorf("invalid relayer address: %w", err)
	}
	return k.checkHotKeyValidatorInSet(ctx, types.GetRelayerAddressKey(accAddr), "relayer")
}

// --- Uniqueness check: ensure address is not registered to a different validator ---

func (k Keeper) isHotKeyTakenByOther(ctx sdk.Context, addr sdk.AccAddress, val sdk.ValAddress) bool {
	allPrefixes := []func(sdk.AccAddress) []byte{
		types.GetOrchestratorAddressKey,
		types.GetBtcSignerAddressKey,
		types.GetJudgeAddressKey,
		types.GetRelayerAddressKey,
	}
	store := k.KVStore(ctx)
	for _, keyFn := range allPrefixes {
		bz := store.Get(keyFn(addr))
		if bz != nil {
			existingVal := sdk.ValAddress(bz)
			if !existingVal.Equals(val) {
				return true
			}
		}
	}
	return false
}

// --- BTC public key functions (unchanged) ---

func (k Keeper) SetBtcPublicKeyForValidator(ctx sdk.Context, validator sdk.ValAddress, btcPk types.BtcPublicKey) ([]byte, error) {
	btcPkBytes, err := hex.DecodeString(btcPk.GetBtcPublicKey())
	if err != nil {
		return nil, fmt.Errorf("invalid btc public key hex encoding (%s): %w", btcPk.GetBtcPublicKey(), err)
	}
	store := k.KVStore(ctx)
	store.Set(types.GetBtcPublicKeyByValidatorKey(validator), btcPkBytes)
	store.Set(types.GetValidatorByBtcPublicKeyKey(btcPk), []byte(validator))

	return btcPkBytes, nil
}

func (k Keeper) GetBtcPublicKeyByValidator(ctx sdk.Context, validator sdk.ValAddress) (btcPublicKey *types.BtcPublicKey, found bool) {
	store := k.KVStore(ctx)
	btcPk := store.Get(types.GetBtcPublicKeyByValidatorKey(validator))
	if btcPk == nil {
		return nil, false
	}

	pk, err := types.NewBtcPublicKey(hex.EncodeToString(btcPk))
	if err != nil {
		return nil, false
	}
	return pk, true
}

func (k Keeper) GetDelegateKeys(ctx sdk.Context) ([]types.MsgSetDelegateAddresses, error) {
	store := k.KVStore(ctx)
	prefix := types.BtcPublicKeyByValidatorKey
	iter := store.Iterator(prefixRange(prefix))
	defer iter.Close()

	btcPublicKeys := make(map[string]string)
	for ; iter.Valid(); iter.Next() {
		key := iter.Key()[len(types.BtcPublicKeyByValidatorKey):]
		value := iter.Value()
		btcPk, err := types.NewBtcPublicKey(hex.EncodeToString(value))
		if err != nil {
			return nil, fmt.Errorf("found invalid btcPk %v under key %v: %w", string(value), key, err)
		}
		valAddress := sdk.ValAddress(key)
		btcPublicKeys[valAddress.String()] = btcPk.GetBtcPublicKey()
	}

	store = k.KVStore(ctx)
	prefix = types.KeyOrchestratorAddress
	iter = store.Iterator(prefixRange(prefix))
	defer iter.Close()

	btcOracleAddresses := make(map[string]string)
	for ; iter.Valid(); iter.Next() {
		key := iter.Key()[len(types.KeyOrchestratorAddress):]
		value := iter.Value()
		orchAddress := sdk.AccAddress(key)
		valAddress := sdk.ValAddress(value)
		btcOracleAddresses[valAddress.String()] = orchAddress.String()
	}

	var result []types.MsgSetDelegateAddresses
	for valAddr, btcPk := range btcPublicKeys {
		oracle, ok := btcOracleAddresses[valAddr]
		if !ok {
			panic("Can't find address")
		}
		result = append(result, types.MsgSetDelegateAddresses{
			ValidatorAddress: valAddr,
			BtcOracleAddress: oracle,
			BtcPublicKey:     btcPk,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].BtcPublicKey < result[j].BtcPublicKey
	})

	return result, nil
}
