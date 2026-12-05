package courseservice

import port "directory/port/course_port"

var _ port.CourseStore = (*Store)(nil)
