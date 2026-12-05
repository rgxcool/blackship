package universityservice

import port "directory/port/university_port"

var _ port.UniversityStore = (*Store)(nil)
