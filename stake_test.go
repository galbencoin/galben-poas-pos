package pos

import (
	"math"
	"testing"
)

func TestStake(t *testing.T) {
	for h, want := range map[uint64]string{10: "0.00000000", 11: "5.00000000", 105120: "4.50000000", 2312640: "0.50000000"} {
		got, err := RequiredStake(h)
		if err != nil || got.String() != want {
			t.Fatal(h, got, err)
		}
		if release, err := ReleaseHeight(h); err != nil || release != h+1 {
			t.Fatal(release, err)
		}
	}
	if _, err := ReleaseHeight(math.MaxUint64); err == nil {
		t.Fatal("overflow")
	}
}
