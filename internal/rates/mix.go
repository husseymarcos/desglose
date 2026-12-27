package rates

import "sort"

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

// MixShares spreads 100% across the given volumes in basis points.
// Each share is rounded down and the remainder goes to the largest
// volumes (earlier first on a tie), so the shares always add to 100%.
func MixShares(volumes []int64) ([]int64, error) {
	if len(volumes) == 0 {
		return nil, ErrInvalidMix
	}
	var total int64
	for _, v := range volumes {
		if v < 0 {
			return nil, ErrInvalidVolume
		}
		total += v
	}
	if total <= 0 {
		return nil, ErrInvalidVolume
	}
	shares := make([]int64, len(volumes))
	var assigned int64
	for i, v := range volumes {
		shares[i] = v * maxShareBps / total
		assigned += shares[i]
	}
	remainder := maxShareBps - assigned
	order := make([]int, len(volumes))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if volumes[a] != volumes[b] {
			return volumes[a] > volumes[b]
		}
		return a < b
	})
	for k := int64(0); k < remainder; k++ {
		shares[order[int(k)%len(order)]]++
	}
	return shares, nil
}
