package universityservice

import "adapter/persistent"

type Store struct {
	*persistent.UniversityRepository
}

func NewStore(r *persistent.UniversityRepository) *Store {
	return &Store{UniversityRepository: r}
}
