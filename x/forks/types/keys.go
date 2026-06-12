package types

import (
	"cosmossdk.io/collections"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

const (
	// ModuleName defines the module name
	ModuleName = "nyks"

	// StoreKey defines the primary module store key
	StoreKey = ModuleName

	// GovModuleName duplicates the gov module's name to avoid a dependency with x/gov.
	GovModuleName = "gov"
)

// ParamsKey is the prefix to retrieve all Params
var ParamsKey = collections.NewPrefix("p_nyks")

var (
	// KeyOrchestratorAddress indexes orchestrator -> validator
	KeyOrchestratorAddress = HashString("KeyOrchestratorAddress")

	// KeyBtcSignerAddress indexes btc signer -> validator
	KeyBtcSignerAddress = HashString("KeyBtcSignerAddress")

	// KeyJudgeAddress indexes judge -> validator
	KeyJudgeAddress = HashString("KeyJudgeAddress")

	// KeyRelayerAddress indexes relayer -> validator
	KeyRelayerAddress = HashString("KeyRelayerAddress")

	// BtcPublicKeyByValidatorKey indexes cosmos validator account addresses
	BtcPublicKeyByValidatorKey = HashString("BtcPublicKeyValidatorKey")

	// ValidatorByBtcPublicKeyKey is used to index btc validator key
	ValidatorByBtcPublicKeyKey = HashString("ValidatorByBtcPublicKeyKey")

	// OracleAttestationKey attestation used in GetAttestationKey
	OracleAttestationKey = HashString("OracleAttestationKey")

	// LastBlockHeightByValidatorKey indexes latest block height by validator
	LastBlockHeightByValidatorKey = HashString("LastBlockHeightByValidatorKey")

	// LastObservedBlockHeightKey indexes the latest block height
	LastObservedBlockHeightKey = HashString("LastObservedBlockHeightKey")

	// KeyValidator returns the following key format
	KeyValidator = HashString("KeyValidator")
)

func KeyPrefix(p string) []byte {
	return []byte(p)
}

// GetValidatorKey returns key for storing delegate addresses by validator
func GetValidatorKey(val sdk.ValAddress) []byte {
	return AppendBytes(KeyValidator, val.Bytes())
}

// GetOrchestratorAddressKey returns key for orchestrator address mapping
func GetOrchestratorAddressKey(orc sdk.AccAddress) []byte {
	return AppendBytes(KeyOrchestratorAddress, orc.Bytes())
}

func GetBtcSignerAddressKey(addr sdk.AccAddress) []byte {
	return AppendBytes(KeyBtcSignerAddress, addr.Bytes())
}

func GetJudgeAddressKey(addr sdk.AccAddress) []byte {
	return AppendBytes(KeyJudgeAddress, addr.Bytes())
}

func GetRelayerAddressKey(addr sdk.AccAddress) []byte {
	return AppendBytes(KeyRelayerAddress, addr.Bytes())
}

// GetBtcPublicKeyByValidatorKey returns key for BTC public key by validator
func GetBtcPublicKeyByValidatorKey(validator sdk.ValAddress) []byte {
	return AppendBytes(BtcPublicKeyByValidatorKey, validator.Bytes())
}

// GetValidatorByBtcPublicKeyKey returns key for validator by BTC public key
func GetValidatorByBtcPublicKeyKey(btcPk BtcPublicKey) []byte {
	return AppendBytes(ValidatorByBtcPublicKeyKey, []byte(btcPk.GetBtcPublicKey()))
}

// GetAttestationKey returns key for attestation by block height and proposal hash
func GetAttestationKey(btcBlockHeight uint64, proposalHash []byte) []byte {
	return AppendBytes(OracleAttestationKey, UInt64Bytes(btcBlockHeight), proposalHash)
}

// GetLastBlockHeightByValidatorKey returns key for latest block height by validator
func GetLastBlockHeightByValidatorKey(validator sdk.ValAddress) []byte {
	return AppendBytes(LastBlockHeightByValidatorKey, validator.Bytes())
}
