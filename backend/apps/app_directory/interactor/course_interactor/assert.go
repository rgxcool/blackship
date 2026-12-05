package courseinteractor

import port "centralize-directory/apps/app_directory/port/course_port"

var _ port.CourseUsecase = (*Interactor)(nil)
