package scheduler

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"
)

func ShardFor(taskID string, count int) int {
	if count < 1 {
		return 0
	}
	sum := sha256.Sum256([]byte(taskID))
	return int(binary.BigEndian.Uint64(sum[:8]) % uint64(count))
}
func UniqueShards(values []int) []int {
	seen := map[int]bool{}
	for _, value := range values {
		seen[value] = true
	}
	out := make([]int, 0, len(seen))
	for value := range seen {
		out = append(out, value)
	}
	sort.Ints(out)
	return out
}
func Partition(ids []string, count int) map[int][]string {
	out := map[int][]string{}
	for _, id := range ids {
		shard := ShardFor(id, count)
		out[shard] = append(out[shard], id)
	}
	return out
}
func OwnershipLoad(totalShards, owned int) float64 {
	if totalShards <= 0 {
		return 0
	}
	return float64(owned) / float64(totalShards)
}
