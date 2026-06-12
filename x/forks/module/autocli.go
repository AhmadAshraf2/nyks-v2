package forks

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"twilight-project/nyks/x/forks/types"
)

func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "Params", Use: "params", Short: "Shows the parameters of the module"},
				{RpcMethod: "GetAttestations", Use: "get-attestations", Short: "Get attestations with optional filters"},
				{
					RpcMethod:      "DelegateKeysByBtcOracleAddress",
					Use:            "delegate-keys-by-btc-oracle-address [btc-oracle-address]",
					Short:          "Query delegate keys by BTC oracle address",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "btcOracleAddress"}},
				},
				{RpcMethod: "DelegateKeysAll", Use: "delegate-keys-all", Short: "Query all delegate keys"},
				{
					RpcMethod:      "DelegateKeysByValidatorAddress",
					Use:            "delegate-keys-by-validator-address [validator-address]",
					Short:          "Query delegate keys by validator address",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "validatorAddress"}},
				},
				{
					RpcMethod:      "DelegateKeysByJudgeAddress",
					Use:            "delegate-keys-by-judge-address [judge-address]",
					Short:          "Query delegate keys by judge address",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "judgeAddress"}},
				},
				{
					RpcMethod:      "DelegateKeysByBtcSignerAddress",
					Use:            "delegate-keys-by-btc-signer-address [btc-signer-address]",
					Short:          "Query delegate keys by BTC signer address",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "btcSignerAddress"}},
				},
				{
					RpcMethod:      "DelegateKeysByZkOracleAddress",
					Use:            "delegate-keys-by-zk-oracle-address [zk-oracle-address]",
					Short:          "Query delegate keys by zk oracle address",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "zkOracleAddress"}},
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{RpcMethod: "UpdateParams", Skip: true},
				{
					RpcMethod: "SetDelegateAddresses",
					Use:       "set-delegate-addresses [validator-address] [btc-oracle-address] [btc-public-key] [zk-oracle-address] [judge-address] [btc-signer-address]",
					Short:     "Set delegate addresses for a validator",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "validatorAddress"}, {ProtoField: "btcOracleAddress"}, {ProtoField: "btcPublicKey"},
						{ProtoField: "zkOracleAddress"}, {ProtoField: "judgeAddress"}, {ProtoField: "btcSignerAddress"},
					},
				},
				{
					RpcMethod: "SeenBtcChainTip",
					Use:       "seen-btc-chain-tip [height] [hash] [btc-oracle-address]",
					Short:     "Report a seen BTC chain tip",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "height"}, {ProtoField: "hash"}, {ProtoField: "btcOracleAddress"},
					},
				},
			},
		},
	}
}
