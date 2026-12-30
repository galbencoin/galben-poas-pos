package pos

// Stake rules compiled into the node. Experimental test networks can replace
// the activation height and the lock through the functions with explicit
// values.
const (
	// First block height at which stake is mandatory.
	StakeActivationHeight = 11

	// Fraction of the base subsidy required as stake (1/2).
	StakeRateNumerator   = 1
	StakeRateDenominator = 2

	// Number of blocks before deposited funds can be reused.
	StakeLockBlocks = 1
)
