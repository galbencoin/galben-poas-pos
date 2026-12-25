package pos

import (
	"errors"
	"math"

	"galben.org/node/internal/monetary"
)

func RequiredStake(height uint64) (monetary.Amount, error) {
	if height < StakeActivationHeight {
		return monetary.Amount{}, nil
	}
	base, err := monetary.BaseSubsidy(height)
	if err != nil {
		return monetary.Amount{}, err
	}
	return base.MulDivFloor(StakeRateNumerator, StakeRateDenominator)
}

func ReleaseHeight(height uint64) (uint64, error) {
	if height == 0 || height > math.MaxUint64-StakeLockBlocks {
		return 0, errors.New("invalid stake height")
	}
	return height + StakeLockBlocks, nil
}
