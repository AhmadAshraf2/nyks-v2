# Centralized 4-Hot-Key Delegation System

## Overview

Validators on the nyks chain operate multiple off-chain services (BTC oracle, judge, BTC signer, zk oracle/relayer). Each service needs its own key to sign transactions. Rather than using the validator's cold operator key on a hot server, the chain supports **delegated hot keys** -- lightweight keys that act on behalf of the validator.

A single `MsgSetDelegateAddresses` transaction, signed by the validator's operator key, registers all 4 hot key addresses at once. After this one-time setup, the cold key can be moved offline. Every message sent by a hot key resolves back to the parent validator on-chain via O(1) reverse-index lookups.

Two layers of access control protect the system:
1. **Message-side checks** (handler level): Each sensitive message handler verifies the sender is the correct hot key type (e.g., judge handlers call `CheckJudgeValidatorInSet`).
2. **Address-side checks** (AnteDecorator): If a tx signer is a registered hot key, it is blocked from sending messages restricted to a different role. This prevents cross-role abuse (e.g. a compromised orchestrator key cannot send judge messages).

---

## Setup: Registering Hot Keys with MsgSetDelegateAddresses

### Prerequisites

- The validator must be in the active bonded set.
- Each hot key address must be a valid bech32 `twilight1...` account address.
- A hot key address cannot be registered to more than one validator (global uniqueness is enforced).

### The Message

`MsgSetDelegateAddresses` is defined in `proto/twilightproject/nyks/forks/tx.proto` and belongs to the **forks** module. It is signed by the validator's operator address (`validatorAddress`).

```protobuf
message MsgSetDelegateAddresses {
  option (cosmos.msg.v1.signer) = "validatorAddress";
  string validatorAddress = 1;   // validator operator (cosmos.ValidatorAddressString)
  string btcOracleAddress = 2;   // orchestrator hot key
  string btcPublicKey     = 3;   // BTC public key (hex) for BTC-side signing
  string zkOracleAddress  = 4;   // relayer hot key
  string judgeAddress     = 5;   // judge hot key
  string btcSignerAddress = 6;   // BTC signer hot key
}
```

### CLI Usage

```bash
nyksd tx forks set-delegate-addresses \
  <validator-address> \
  <btc-oracle-address> \
  <btc-public-key> \
  <zk-oracle-address> \
  <judge-address> \
  <btc-signer-address> \
  --from <validator-key>
```

Example:
```bash
nyksd tx forks set-delegate-addresses \
  twilightvaloper1abc... \
  twilight1orc... \
  02a1633cafcc01ebfb6d78e39f687a1f0995c62fc95f51ead10a02ee0be551b5dc \
  twilight1relay... \
  twilight1judge... \
  twilight1signer... \
  --from myvalidator --chain-id nyks-1 --fees 500unyks
```

### What Happens On-Chain

1. **Validation**: The handler checks the validator is bonded and each non-empty address is valid bech32.
2. **Uniqueness check**: Each hot key is checked against all 4 index types to ensure it is not already registered to a different validator (`isHotKeyTakenByOther`).
3. **Merge on update**: If the validator already has delegate addresses registered, the existing record is loaded. Only non-empty fields in the new message overwrite the old values. This allows partial updates (e.g. rotating just the judge key without re-submitting all 4).
4. **Index cleanup + rewrite**: Old reverse indexes are deleted, the merged record is stored under the validator key, and new reverse indexes are written for all non-empty hot key fields.

### Storage Layout

All delegate key data lives in the **forks** module KV store:

| Key Pattern | Value | Purpose |
|-------------|-------|---------|
| `KeyValidator + valAddr` | Marshaled `MsgSetDelegateAddresses` | Primary record |
| `KeyOrchestratorAddress + accAddr` | `valAddr` bytes | Reverse index: orchestrator -> validator |
| `KeyBtcSignerAddress + accAddr` | `valAddr` bytes | Reverse index: BTC signer -> validator |
| `KeyJudgeAddress + accAddr` | `valAddr` bytes | Reverse index: judge -> validator |
| `KeyRelayerAddress + accAddr` | `valAddr` bytes | Reverse index: relayer (zkOracle) -> validator |

All lookups are O(1). No iteration is needed to resolve a hot key to its validator.

---

## The 4 Hot Key Roles

| # | Role | Proto Field | Description | Role-Restricted Messages |
|---|------|-------------|-------------|--------------------------|
| 1 | **Orchestrator** | `btcOracleAddress` | Watches the BTC chain, reports deposits and chain tips | `MsgSeenBtcChainTip`, `MsgConfirmBtcDeposit`, `MsgSweepProposal` |
| 2 | **BTC Signer** | `btcSignerAddress` | Signs BTC sweep and refund transactions | `MsgSignRefund`, `MsgSignSweep` |
| 3 | **Judge** | `judgeAddress` | Manages reserves, proposes sweeps, broadcasts signed BTC txs | `MsgProposeSweepAddress`, `MsgRegisterReserveAddress`, `MsgConfirmBtcWithdraw`, `MsgProposeRefundHash`, `MsgUnsignedTxSweep`, `MsgUnsignedTxRefund`, `MsgBroadcastTxSweep`, `MsgBroadcastTxRefund` |
| 4 | **Relayer** | `zkOracleAddress` | Relays zk proofs and transfer transactions | _(none -- all relayer-relevant messages are unrestricted)_ |

**Role-restricted** means: only the designated hot key role (or a non-hot-key address) can send the message.

### Flexible Deployment

A validator can run all 4 roles on one server (same key for all), or split them across separate machines. The only constraint is that each address must be globally unique -- you cannot reuse the same address for two different roles across different validators.

If a validator wants to run only a subset of roles (e.g. orchestrator + BTC signer but not judge), they simply leave the unwanted fields empty in `MsgSetDelegateAddresses`. Fields can be added later via a partial update.

---

## Unrestricted Messages

These messages can be sent by **any** address -- hot keys, validators, or regular users:

- `MsgTransferTx`, `MsgMintBurnTradingBtc` (zkos module)
- `MsgRegisterBtcDepositAddress`, `MsgUpdateBtcDepositAddress`, `MsgWithdrawBtcRequest` (bridge module, end-user)
- `MsgSignerApplication` (validator-gated: signer must be a bonded validator)
- `MsgSetDelegateAddresses`, `MsgBootstrapFragment`, `MsgAcceptSigners` (bootstrap phase, validator-signed)
- All standard cosmos messages (`bank/MsgSend`, `staking/MsgDelegate`, `gov`, IBC, etc.)

---

## HotKeyRoleGuard AnteDecorator

A custom `HotKeyRoleGuardDecorator` (`x/forks/ante/hotkey_guard.go`) sits in the ante handler chain. It enforces that hot keys cannot impersonate other roles.

### Logic

```
for each tx signer:
    role = GetHotKeyRole(signer)       // checks 4 KV indexes, O(1) each
    if role == none: skip              // not a hot key, no restrictions
    for each message in tx:
        restrictedTo = allRoleRestrictedMsgs[msgTypeURL]
        if restrictedTo == "": allow   // unrestricted message
        if restrictedTo == role: allow // correct role
        else: REJECT ("hot key role X cannot send role Y message")
```

The decorator uses `sdk.MsgTypeURL(msg)` which returns type URLs in `/package.MsgName` format (e.g. `/twilightproject.nyks.bridge.MsgSignSweep`). A static map of 13 entries maps each restricted message to its owning role.

### Example Scenarios

| Sender | Message | Result |
|--------|---------|--------|
| Regular user | MsgTransferTx | Pass (unrestricted) |
| Relayer hot key | MsgTransferTx | Pass (unrestricted) |
| Relayer hot key | MsgMintBurnTradingBtc | Pass (unrestricted) |
| Relayer hot key | bank/MsgSend | Pass (unrestricted) |
| Relayer hot key | MsgSignSweep | **Reject** (BTC signer restricted) |
| Orchestrator hot key | MsgSeenBtcChainTip | Pass (correct role) |
| Orchestrator hot key | MsgSignRefund | **Reject** (BTC signer restricted) |
| Judge hot key | MsgProposeSweepAddress | Pass (correct role) |
| Judge hot key | MsgTransferTx | Pass (unrestricted) |
| Judge hot key | MsgSignSweep | **Reject** (BTC signer restricted) |

### Ante Handler Chain Order

The custom chain (`app/ante.go`) replicates the SDK default decorators and inserts the guard before fee deduction:

```
 1. SetUpContextDecorator
 2. ExtensionOptionsDecorator
 3. ValidateBasicDecorator
 4. TxTimeoutHeightDecorator
 5. ValidateMemoDecorator
 6. ConsumeGasForTxSizeDecorator
 7. >>> HotKeyRoleGuardDecorator <<<    <-- inserted here
 8. DeductFeeDecorator
 9. SetPubKeyDecorator
10. ValidateSigCountDecorator
11. SigGasConsumeDecorator
12. SigVerificationDecorator
13. IncrementSequenceDecorator
```

The guard runs before fee deduction so that rejected transactions do not consume fees.

Enabled by setting `SkipAnteHandler: true` in the tx config module (`app/app_config.go`) and calling `app.SetAnteHandler()` after `appBuilder.Build()` in `app/app.go`.

### Known Limitation

`authz.MsgExec` wraps inner messages. The decorator checks tx-level signers, not authz inner messages. A hot key could use an explicit authz grant to execute cross-role messages via MsgExec. This is acceptable since authz grants must be explicitly created by the granter.

---

## On-Chain Identity and Attribution

When a hot key sends a message, the transaction shows the **hot key address** as the signer on-chain. However, the chain resolves the hot key back to the parent validator internally for all protocol logic:

- **Attestation** (orchestrator messages like `MsgConfirmBtcDeposit`, `MsgSweepProposal`): The orchestrator address is resolved to the validator via `CheckOrchestratorValidatorInSet`. The attestation is recorded under the **validator**, and any slashing penalty is applied to the validator's stake.
- **Judge messages** (e.g. `MsgBroadcastTxSweep`): The judge address is resolved to the validator via `CheckJudgeValidatorInSet`. The validator is the accountable party.
- **BTC signer messages** (`MsgSignRefund`, `MsgSignSweep`): Resolved via `CheckBtcSignerValidatorInSet`.
- **Relayer messages** (`MsgTransferTx`, etc.): These are unrestricted and do not go through a role-check in the handler. The relayer can operate as a validator's grantee via authz for fee grants.

---

## Bootstrap-Phase Messages

These messages are signed by the **validator's operator key** (cold key) during initial setup. They were migrated from hot-key signers to validator signers as part of this system:

| Message | Module | Previous Signer | Current Signer |
|---------|--------|-----------------|----------------|
| `MsgSetDelegateAddresses` | forks | `btcOracleAddress` | **`validatorAddress`** |
| `MsgBootstrapFragment` | bridge | `judgeAddress` | **`validatorAddress`** |
| `MsgAcceptSigners` | volt | `judgeAddress` | **`validatorAddress`** |

---

## End-User Messages (unchanged)

These messages are signed by the end user's twilight address and are unrelated to the hot key system:

| Message | Signer |
|---------|--------|
| `MsgRegisterBtcDepositAddress` | `twilightAddress` |
| `MsgUpdateBtcDepositAddress` | `twilightAddress` |
| `MsgWithdrawBtcRequest` | `twilightAddress` |
| `MsgMintBurnTradingBtc` | `twilightAddress` |

## Validator-Gated Messages

| Message | Signer | Validator Check |
|---------|--------|-----------------|
| `MsgSignerApplication` | `signerAddress` | The handler converts `signerAddress` to a `ValAddress` and checks that the corresponding validator is bonded. Only active validators can apply as fragment signers. |

---

## Query Endpoints

All queries are in the **forks** module. Available via gRPC, REST, and CLI:

| RPC | CLI Command | Description |
|-----|-------------|-------------|
| `DelegateKeysAll` | `delegate-keys-all` | List all registered delegate key sets |
| `DelegateKeysByValidatorAddress` | `delegate-keys-by-validator-address` | Look up by validator operator address |
| `DelegateKeysByBtcOracleAddress` | `delegate-keys-by-btc-oracle-address` | Look up by orchestrator address |
| `DelegateKeysByBtcSignerAddress` | `delegate-keys-by-btc-signer-address` | Look up by BTC signer address |
| `DelegateKeysByJudgeAddress` | `delegate-keys-by-judge-address` | Look up by judge address |
| `DelegateKeysByZkOracleAddress` | `delegate-keys-by-zk-oracle-address` | Look up by relayer/zk oracle address |

Example:
```bash
nyksd query forks delegate-keys-by-validator-address twilightvaloper1abc...
```

---

## Complete Message Reference

### Orchestrator Messages (btcOracleAddress)

| Message | Module | Handler Check |
|---------|--------|---------------|
| `MsgSeenBtcChainTip` | forks | `CheckOrchestratorValidatorInSet` |
| `MsgConfirmBtcDeposit` | bridge | `CheckOrchestratorValidatorInSet` |
| `MsgSweepProposal` | bridge | `CheckOrchestratorValidatorInSet` |

### BTC Signer Messages (btcSignerAddress)

| Message | Module | Handler Check |
|---------|--------|---------------|
| `MsgSignRefund` | bridge | `CheckBtcSignerValidatorInSet` |
| `MsgSignSweep` | bridge | `CheckBtcSignerValidatorInSet` |

### Judge Messages (judgeAddress)

| Message | Module | Handler Check |
|---------|--------|---------------|
| `MsgProposeSweepAddress` | bridge | `CheckJudgeValidatorInSet` |
| `MsgRegisterReserveAddress` | bridge | `CheckJudgeValidatorInSet` |
| `MsgConfirmBtcWithdraw` | bridge | `CheckJudgeValidatorInSet` |
| `MsgProposeRefundHash` | bridge | `CheckJudgeValidatorInSet` |
| `MsgUnsignedTxSweep` | bridge | `CheckJudgeValidatorInSet` |
| `MsgUnsignedTxRefund` | bridge | `CheckJudgeValidatorInSet` |
| `MsgBroadcastTxSweep` | bridge | `CheckJudgeValidatorInSet` |
| `MsgBroadcastTxRefund` | bridge | `CheckJudgeValidatorInSet` |

### Relayer Messages (zkOracleAddress)

| Message | Module | Handler Check |
|---------|--------|---------------|
| `MsgTransferTx` | zkos | _(none -- ungated)_ |
| `MsgMintBurnTradingBtc` | zkos | _(none -- ungated)_ |

The relayer has no role-restricted messages. Its protection comes from the AnteDecorator blocking it from sending messages restricted to other roles.

---

## Proto Changes Summary

### `forks/tx.proto`

`MsgSetDelegateAddresses` expanded from 3 fields to 6:
```
validatorAddress = 1  (was btcOracleAddress, now cosmos.ValidatorAddressString)
btcOracleAddress = 2  (orchestrator)
btcPublicKey     = 3  (unchanged)
zkOracleAddress  = 4  (relayer)
judgeAddress     = 5  (NEW)
btcSignerAddress = 6  (NEW)
```

`MsgSeenBtcChainTip` signer field renamed from `oracleAddress` to `btcOracleAddress`.

### `forks/query.proto`

4 new query RPCs:
- `DelegateKeysByValidatorAddress`
- `DelegateKeysByJudgeAddress`
- `DelegateKeysByBtcSignerAddress`
- `DelegateKeysByZkOracleAddress`

### `forks/genesis.proto`

Added `repeated MsgSetDelegateAddresses delegate_addresses = 2` to `GenesisState`.

### `bridge/tx.proto`

- `MsgBootstrapFragment` signer changed from `judgeAddress` to `validatorAddress`, added `cosmos_proto.scalar` annotation.
- `MsgConfirmBtcDeposit`: `oracleAddress` field renamed to `btcOracleAddress` (field + signer annotation).
- `MsgSweepProposal`: `oracleAddress` field renamed to `btcOracleAddress` (field + signer annotation).

### `volt/tx.proto`

`MsgAcceptSigners` added `validatorAddress` field 4, signer changed to `validatorAddress`.

---

## Module Changes

### Forks Module (centralized storage)

**`x/forks/types/keys.go`** -- New KV store index prefixes:
- `KeyBtcSignerAddress` (BTC signer -> validator)
- `KeyJudgeAddress` (judge -> validator)
- `KeyRelayerAddress` (relayer/zkOracle -> validator)

**`x/forks/keeper/keeper_delegate_key.go`** -- Rewritten:
- `SetDelegateAddresses` -- deletes old indexes before writing, merges non-empty fields on update, writes reverse indexes for all 4 hot key types
- `getValidatorByHotKey` -- generic O(1) index lookup
- `GetDelegateAddressesByValidator/Orchestrator/BtcSigner/Judge/Relayer` -- all O(1)
- `CheckOrchestratorValidatorInSet` -- refactored from O(n) linear scan to O(1)
- `CheckBtcSignerValidatorInSet`, `CheckJudgeValidatorInSet`, `CheckRelayerValidatorInSet` -- NEW
- `isHotKeyTakenByOther` -- enforces global uniqueness across all 4 index types

**`x/forks/keeper/hot_key_role.go`** (NEW):
- `GetHotKeyRole(ctx, addr)` -- checks all 4 indexes, returns which role the address has (at most 4 O(1) KV reads)

**`x/forks/ante/hotkey_guard.go`** (NEW):
- `HotKeyRoleGuardDecorator` -- the AnteDecorator that enforces cross-role restrictions

**`x/forks/types/errors.go`** -- New sentinel errors:
- `ErrBtcSignerNotRegistered`
- `ErrJudgeNotRegistered`
- `ErrRelayerNotRegistered`
- `ErrDuplicateHotKey`

**`x/forks/keeper/genesis.go`** -- `InitGenesis`/`ExportGenesis` now handle `DelegateAddresses` list.

**`x/forks/module/autocli.go`** -- `set-delegate-addresses` TX command takes 6 positional args; 4 new query commands.

### Bridge Module

| Handler | What Changed |
|---------|-------------|
| `msg_server_confirm_btc_deposit.go` | `oracleAddress` field access changed to `btcOracleAddress` |
| `msg_server_sweep_proposal.go` | `oracleAddress` field access changed to `btcOracleAddress` |
| `msg_server_sign_refund.go` | Added `CheckBtcSignerValidatorInSet` validation |
| `msg_server_sign_sweep.go` | Added `CheckBtcSignerValidatorInSet` validation |
| `msg_server_propose_sweep_address.go` | Switched from bridge-local `CheckJudgeValidatorInSet` to forks `NyksKeeper.CheckJudgeValidatorInSet` |
| `msg_server_register_reserve_address.go` | Same judge migration |
| `msg_server_confirm_btc_withdraw.go` | Replaced both `CheckJudgeValidatorInSet` + `GetValidatorAddressForJudgeAddress` with single forks call |
| `msg_server_propose_refund_hash.go` | **BUG FIX**: had NO judge validation before, now added |
| `msg_server_unsigned_tx_sweep.go` | Same judge migration |
| `msg_server_unsigned_tx_refund.go` | Same judge migration |
| `msg_server_broadcast_tx_sweep.go` | Same judge migration |
| `msg_server_broadcast_tx_refund.go` | Same judge migration |
| `msg_server_bootstrap_fragment.go` | Full rewrite -- now validator-signed, looks up judge from forks delegate keys |

**Removed 5 deprecated functions** from `keeper_deposit_key.go`:
- `SetJudgeAddressForValidatorAddress`
- `GetJudgeAddressForValidatorAddress`
- `GetValidatorAddressForJudgeAddress`
- `CheckJudgeValidatorInSet` (bridge-local version)
- `IterateRegisteredJudges`

**Query handlers migrated**: `RegisteredJudges` and `RegisteredJudgeAddressByValidatorAddress` now use the centralized forks keeper.

**`types/types.go`**: `MsgConfirmBtcDeposit.GetProposarOrchestrator()` updated to read `BtcOracleAddress` field.

**`expected_keepers.go`**: `NyksKeeper` interface includes `CheckOrchestratorValidatorInSet`, `CheckBtcSignerValidatorInSet`, `CheckJudgeValidatorInSet`, `GetDelegateAddressesByValidator`, `GetAllDelegateAddresses`, and `ClaimHandlerCommon`.

### Volt Module

- `expected_keepers.go` -- added `NyksKeeper` interface with `GetDelegateAddressesByValidator`, added `StakingKeeper` interface with `GetValidator`
- `keeper.go` -- added `NyksKeeper` and `StakingKeeper` fields
- `depinject.go` -- wired `StakingKeeper` from depinject
- `msg_server_accept_signers.go` -- signer is now `validatorAddress`; looks up judge from forks keeper to verify fragment ownership
- `msg_server_signer_application.go` -- added bonded validator check: converts `signerAddress` to `ValAddress` and verifies the validator is bonded. Only active validators can apply as fragment signers.

### Zkos Module

- `msg_server_transfer_tx.go` -- `MsgTransferTx` is now fully ungated (removed `CheckRelayerValidatorInSet` call). Cross-role protection handled by the AnteDecorator.
- Removed `NyksKeeper` dependency from zkos keeper entirely.

---

## App Wiring

### `app/app_config.go`

```go
Config: appconfig.WrapAny(&txconfigv1.Config{SkipAnteHandler: true}),
```

This tells the SDK not to register its default ante handler, so we can supply our own.

### `app/app.go`

Cross-module keeper wiring (after `depinject.Inject`, before `appBuilder.Build()`):
```go
app.ForksKeeper.VoltKeeper = &app.VoltKeeper
app.ForksKeeper.AttestationHandler = forksmodulekeeper.AttestationHandler{Keeper: app.ForksKeeper}
app.BridgeKeeper.NyksKeeper = app.ForksKeeper
app.BridgeKeeper.VoltKeeper = &app.VoltKeeper
app.VoltKeeper.NyksKeeper = app.ForksKeeper
app.ZkosKeeper.VoltKeeper = &app.VoltKeeper
```

Custom ante handler (after `appBuilder.Build()`):
```go
anteHandler, err := NewAnteHandler(AnteHandlerOptions{
    HandlerOptions: ante.HandlerOptions{
        AccountKeeper:   app.AuthKeeper,
        BankKeeper:      app.BankKeeper,
        SignModeHandler: app.txConfig.SignModeHandler(),
        SigGasConsumer:  ante.DefaultSigVerificationGasConsumer,
    },
    ForksKeeper: app.ForksKeeper,
})
app.SetAnteHandler(anteHandler)
```

### `app/ante.go`

`AnteHandlerOptions` extends the SDK's `ante.HandlerOptions` with `ForksKeeper *forkskeeper.Keeper`. The `NewAnteHandler` function builds the full decorator chain including `HotKeyRoleGuardDecorator`.
