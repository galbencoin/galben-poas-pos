// Package pos calculates how much stake a block needs and when it is
// released. It does not inspect balances or deposits.
package pos

import (
	"errors"
	"math"

	"galben.org/node/internal/monetary"
)

// RequiredStake returns the minimum total stake with the compiled rules.
func RequiredStake(height uint64) (monetary.Amount, error) {
	return RequiredStakeFrom(height, StakeActivationHeight)
}

// RequiredStakeFrom returns the minimum total stake when the rule starts at
// activation. It is zero below that height.
func RequiredStakeFrom(height, activation uint64) (monetary.Amount, error) {
	if height < activation {
		return monetary.Amount{}, nil
	}
	base, err := monetary.BaseSubsidy(height)
	if err != nil {
		return monetary.Amount{}, err
	}
	// The base subsidy is used before the fee deduction, so fees do not
	// affect the required stake.
	return base.MulDivFloor(StakeRateNumerator, StakeRateDenominator)
}

// ReleaseHeight returns the first height at which a deposit can be reused.
func ReleaseHeight(height uint64) (uint64, error) {
	return ReleaseAfter(height, StakeLockBlocks)
}

// ReleaseAfter returns height+lock. It rejects genesis, a zero lock and an
// overflow of the height.
func ReleaseAfter(height, lock uint64) (uint64, error) {
	if height == 0 || lock == 0 || height > math.MaxUint64-lock {
		return 0, errors.New("invalid stake height or lock")
	}
	return height + lock, nil
}
