package activitylogservice

import "adapter/persistent"

type Store struct {
	*persistent.ActivityLogRepository
}

func NewStore(repository *persistent.ActivityLogRepository) *Store {
	return &Store{ActivityLogRepository: repository}
}
