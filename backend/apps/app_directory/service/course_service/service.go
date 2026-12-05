package courseservice

import "adapter/persistent"

type Store struct {
	*persistent.CourseRepository
}

func NewStore(r *persistent.CourseRepository) *Store {
	return &Store{CourseRepository: r}
}
