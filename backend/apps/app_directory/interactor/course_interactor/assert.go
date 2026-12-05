package courseinteractor

import port "directory/port/course_port"

var _ port.CourseUsecase = (*Interactor)(nil)
