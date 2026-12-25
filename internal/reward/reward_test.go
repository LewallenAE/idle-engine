package reward

import "testing"

func TestRewardNegativeOneToZero(t *testing.T) {
	if got := Credits(-1); got != 0 {
		t.Fatalf("got: %d, want: %d", got, 0)
	}
}

func TestRewardZeroToZero(t *testing.T) {
	if got := Credits(0); got != 0 {
		t.Fatalf("got: %d, want: %d", got, 0)
	}
}

func TestRewardFourToTwelve(t *testing.T) {
	if got := Credits(4); got != 12 {
		t.Fatalf("got: %d, want: %d", got, 12)
	}
}

func TestRewardSeventyFiveToOneHundredEighty(t *testing.T) {
	if got := Credits(75); got != 180 {
		t.Fatalf("got: %d, want: %d", got, 180)
	}
}

func TestRewardSixtyToOneHundredEighty(t *testing.T) {
	if got := Credits(60); got != 180 {
		t.Fatalf("got: %d, want: %d", got, 180)
	}
}
