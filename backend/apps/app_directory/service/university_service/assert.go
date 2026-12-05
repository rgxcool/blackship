package universityservice

import port "centralize-directory/apps/app_directory/port/university_port"

var _ port.UniversityStore = (*Store)(nil)
