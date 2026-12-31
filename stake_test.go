// Required stake and release heights.

package pos

import (
	"math"
	"testing"
)

func TestStake(t *testing.T) {
	for h, want := range map[uint64]string{10: "0.00000000", 11: "5.00000000", 105120: "4.50000000", 2312640: "0.50000000"} {
		got, err := RequiredStakeFrom(h, StakeActivationHeight)
		if err != nil || got.String() != want {
			t.Fatal(h, got, err)
		}
		if release, err := ReleaseAfter(h, StakeLockBlocks); err != nil || release != h+1 {
			t.Fatal(release, err)
		}
	}
	if _, err := ReleaseAfter(math.MaxUint64, StakeLockBlocks); err == nil {
		t.Fatal("overflow")
	}
}

func TestStakeParameters(t *testing.T) {
	for _, c := range []struct {
		height, activation uint64
		want               string
	}{
		{1, 2, "0.00000000"},
		{2, 2, "5.00000000"},
		{11, 12, "0.00000000"},
		{12, 12, "5.00000000"},
		// Last height before the permanent floor, with an odd base subsidy.
		{2312639, 11, "0.54709494"},
	} {
		got, err := RequiredStakeFrom(c.height, c.activation)
		if err != nil || got.String() != c.want {
			t.Fatal(c, got, err)
		}
	}
	for _, c := range []struct{ height, lock, want uint64 }{
		{5, 3, 8},
		{math.MaxUint64 - 1, 1, math.MaxUint64},
	} {
		if got, err := ReleaseAfter(c.height, c.lock); err != nil || got != c.want {
			t.Fatal(c, got, err)
		}
	}
	for _, c := range []struct{ height, lock uint64 }{
		{0, 1},
		{1, 0},
		{math.MaxUint64 - 2, 3},
	} {
		if got, err := ReleaseAfter(c.height, c.lock); err == nil {
			t.Fatal(c, got)
		}
	}
}
