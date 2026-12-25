package rates

// SplitVolume spreads a monthly volume over a mix given in basis points, which
// must add up to 100%. Every part is rounded down and the remainder goes to the
// largest one, or to the first of them on a tie, so the parts add up to volume.
func SplitVolume(volume int64, mix []int64) ([]int64, error) {
	if volume <= 0 {
		return nil, ErrInvalidVolume
	}
	if volume > MaxVolume {
		return nil, ErrVolumeTooLarge
	}

	var sum int64
	for _, share := range mix {
		if !validShare(share) {
			return nil, ErrInvalidMix
		}
		sum += share
	}
	if sum != maxShareBps {
		return nil, ErrInvalidMix
	}

	parts := make([]int64, len(mix))
	largest, left := 0, volume
	for i, share := range mix {
		parts[i] = volume * share / maxShareBps
		left -= parts[i]
		if share > mix[largest] {
			largest = i
		}
	}
	parts[largest] += left
	return parts, nil
}
