package app

import "hash/fnv"

const taskStorageLockShardCount = 64

// lockUserTaskStorage serializes task/API-log quota accounting per user via a
// fixed striped mutex array so one heavy account never blocks unrelated users.
func (s *Service) lockUserTaskStorage(userID string) func() {
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(userID))
	mu := &s.taskStorageShards[hasher.Sum32()%taskStorageLockShardCount]
	mu.Lock()
	return mu.Unlock
}
