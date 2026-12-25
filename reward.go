package main

import "idle-engine/internal/reward"

func Reward(elapsedMinutes int64) int64 {
	return reward.Credits(elapsedMinutes)
}
