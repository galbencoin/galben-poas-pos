package pos

import (
	"errors"
	"math"

	"galben.org/node/internal/monetary"
)

func RequiredStake(height uint64) (monetary.Amount, error) {
	return RequiredStakeFrom(height, StakeActivationHeight)
}

func RequiredStakeFrom(height, activation uint64) (monetary.Amount, error) {
	if height < activation {
		return monetary.Amount{}, nil
	}
	base, err := monetary.BaseSubsidy(height)
	if err != nil {
		return monetary.Amount{}, err
	}
	return base.MulDivFloor(StakeRateNumerator, StakeRateDenominator)
}

func ReleaseHeight(height uint64) (uint64, error) {
	return ReleaseAfter(height, StakeLockBlocks)
}

func ReleaseAfter(height, lock uint64) (uint64, error) {
	if height == 0 || lock == 0 || height > math.MaxUint64-lock {
		return 0, errors.New("invalid stake height or lock")
	}
	return height + lock, nil
}
