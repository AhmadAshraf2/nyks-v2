package types

import (
	"context"

	"cosmossdk.io/core/address"
	sdk "github.com/cosmos/cosmos-sdk/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"

	forkstypes "twilight-project/nyks/x/forks/types"
)

// AccountKeeper defines the expected interface for the Auth module.
type AccountKeeper interface {
	AddressCodec() address.Codec
	GetAccount(context.Context, sdk.AccAddress) sdk.AccountI
	GetModuleAddress(name string) sdk.AccAddress
	GetModuleAccount(ctx context.Context, name string) sdk.ModuleAccountI
}

// BankKeeper defines the expected interface needed to retrieve account balances.
type BankKeeper interface {
	SendCoinsFromModuleToAccount(ctx context.Context, senderModule string, recipientAddr sdk.AccAddress, amt sdk.Coins) error
	SendCoinsFromAccountToModule(ctx context.Context, senderAddr sdk.AccAddress, recipientModule string, amt sdk.Coins) error
	BurnCoins(ctx context.Context, name string, amt sdk.Coins) error
	GetBalance(ctx context.Context, addr sdk.AccAddress, denom string) sdk.Coin
	SpendableCoins(context.Context, sdk.AccAddress) sdk.Coins
}

// BridgeKeeper defines the expected interface for the bridge module.
type BridgeKeeper interface {
	CheckandConfirmUserDeposit(ctx context.Context, twilightAddress sdk.AccAddress) error
}

// StakingKeeper defines the expected interface for the staking module.
type StakingKeeper interface {
	GetValidator(ctx context.Context, addr sdk.ValAddress) (stakingtypes.Validator, error)
}

// NyksKeeper defines the expected interface for the forks module (delegate key lookups).
type NyksKeeper interface {
	GetDelegateAddressesByValidator(ctx sdk.Context, val sdk.ValAddress) (*forkstypes.MsgSetDelegateAddresses, bool)
}
