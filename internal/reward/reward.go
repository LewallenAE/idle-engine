package reward

func Credits(elapsedMinutes int64) int64 {
	if elapsedMinutes <= 0 {
		return 0
	}
	if elapsedMinutes > 60 {
		elapsedMinutes = 60
	}
	return elapsedMinutes * 3
}
