package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"twilight-project/nyks/x/forks/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) DelegateKeysByBtcOracleAddress(goCtx context.Context, req *types.QueryDelegateKeysByBtcOracleAddressRequest) (*types.QueryDelegateKeysByBtcOracleAddressResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	accAddr, err := sdk.AccAddressFromBech32(req.BtcOracleAddress)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid btc oracle address: %s", err.Error())
	}

	delegateAddresses, found := q.k.GetDelegateAddressesByOrchestrator(ctx, accAddr)
	if !found {
		return nil, status.Error(codes.NotFound, "delegate addresses not found for given btc oracle address")
	}

	return &types.QueryDelegateKeysByBtcOracleAddressResponse{
		Addresses: *delegateAddresses,
	}, nil
}

func (q queryServer) DelegateKeysAll(goCtx context.Context, req *types.QueryDelegateKeysAllRequest) (*types.QueryDelegateKeysAllResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	allAddresses, err := q.k.GetAllDelegateAddresses(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get all delegate addresses: %s", err.Error())
	}

	return &types.QueryDelegateKeysAllResponse{
		Addresses: allAddresses,
	}, nil
}

func (q queryServer) DelegateKeysByValidatorAddress(goCtx context.Context, req *types.QueryDelegateKeysByValidatorAddressRequest) (*types.QueryDelegateKeysByValidatorAddressResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	valAddr, err := sdk.ValAddressFromBech32(req.ValidatorAddress)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid validator address: %s", err.Error())
	}

	delegateAddresses, found := q.k.GetDelegateAddressesByValidator(ctx, valAddr)
	if !found {
		return nil, status.Error(codes.NotFound, "delegate addresses not found for given validator address")
	}

	return &types.QueryDelegateKeysByValidatorAddressResponse{
		Addresses: *delegateAddresses,
	}, nil
}

func (q queryServer) DelegateKeysByJudgeAddress(goCtx context.Context, req *types.QueryDelegateKeysByJudgeAddressRequest) (*types.QueryDelegateKeysByJudgeAddressResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	accAddr, err := sdk.AccAddressFromBech32(req.JudgeAddress)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid judge address: %s", err.Error())
	}

	delegateAddresses, found := q.k.GetDelegateAddressesByJudge(ctx, accAddr)
	if !found {
		return nil, status.Error(codes.NotFound, "delegate addresses not found for given judge address")
	}

	return &types.QueryDelegateKeysByJudgeAddressResponse{
		Addresses: *delegateAddresses,
	}, nil
}

func (q queryServer) DelegateKeysByBtcSignerAddress(goCtx context.Context, req *types.QueryDelegateKeysByBtcSignerAddressRequest) (*types.QueryDelegateKeysByBtcSignerAddressResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	accAddr, err := sdk.AccAddressFromBech32(req.BtcSignerAddress)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid btc signer address: %s", err.Error())
	}

	delegateAddresses, found := q.k.GetDelegateAddressesByBtcSigner(ctx, accAddr)
	if !found {
		return nil, status.Error(codes.NotFound, "delegate addresses not found for given btc signer address")
	}

	return &types.QueryDelegateKeysByBtcSignerAddressResponse{
		Addresses: *delegateAddresses,
	}, nil
}

func (q queryServer) DelegateKeysByZkOracleAddress(goCtx context.Context, req *types.QueryDelegateKeysByZkOracleAddressRequest) (*types.QueryDelegateKeysByZkOracleAddressResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	accAddr, err := sdk.AccAddressFromBech32(req.ZkOracleAddress)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid zk oracle address: %s", err.Error())
	}

	delegateAddresses, found := q.k.GetDelegateAddressesByRelayer(ctx, accAddr)
	if !found {
		return nil, status.Error(codes.NotFound, "delegate addresses not found for given zk oracle address")
	}

	return &types.QueryDelegateKeysByZkOracleAddressResponse{
		Addresses: *delegateAddresses,
	}, nil
}
