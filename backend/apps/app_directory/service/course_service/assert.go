package courseservice

import port "centralize-directory/apps/app_directory/port/course_port"

var _ port.CourseStore = (*Store)(nil)
