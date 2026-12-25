package main

import "testing"

func TestRewardNegativeOneToZero(t *testing.T) {
	if got := Reward(-1); got != 0 {
		t.Fatalf("got: %d, want: %d", got, 0)
	}
}

func TestRewardZeroToZero(t *testing.T) {
	if got := Reward(0); got != 0 {
		t.Fatalf("got: %d, want: %d", got, 0)
	}
}

func TestRewardFourToTwelve(t *testing.T) {
	if got := Reward(4); got != 12 {
		t.Fatalf("got: %d, want: %d", got, 12)
	}
}

func TestRewardSeventyFiveToOneHundredEighty(t *testing.T) {
	if got := Reward(75); got != 180 {
		t.Fatalf("got: %d, want: %d", got, 180)
	}
}

func TestRewardSixtyToOneHundredEighty(t *testing.T) {
	if got := Reward(60); got != 180 {
		t.Fatalf("got: %d. want: %d", got, 180)
	}
}
