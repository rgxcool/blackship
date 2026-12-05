package privateuniversity

import (
	"centralize-directory/packages/common"
	"strings"

	domain "centralize-directory/apps/app_directory/domain/university"
	port "centralize-directory/apps/app_directory/port/university_port"
)

func toCreateInput(r *common.EnterpriseRequest[CreateUniversityPayload]) port.CreateInput {
	b := r.Body

	in := port.CreateInput{
		EnterpriseID:            r.EnterpriseID,
		CreatedByEnterpriseName: b.CreatedByEnterpriseName,
		Name:                    b.Name,
		CountryISO:              b.CountryISO,
		LogoURL:                 b.LogoURL,
		Website:                 b.Website,
		BasicDescription:        b.BasicDescription,
		Email:                   b.Email,
		Location:                b.Location,
		State:                   b.State,
		EducationLevels:         b.EducationLevels,
		Campuses:                campusesToDomain(b.Campuses),
	}

	if b.Details != nil {
		in.Details = detailsToDomain(*b.Details)
	}

	return in
}

func toUpdateInput(r *common.EnterpriseRequest[UpdateUniversityPayload]) port.UpdateInput {
	b := r.Body

	in := port.UpdateInput{
		EnterpriseID:            r.EnterpriseID,
		ID:                      b.ID,
		CreatedByEnterpriseName: b.CreatedByEnterpriseName,
		Name:                    b.Name,
		LogoURL:                 b.LogoURL,
		Website:                 b.Website,
		BasicDescription:        b.BasicDescription,
		Email:                   b.Email,
		Location:                b.Location,
		State:                   b.State,
		EducationLevels:         b.EducationLevels,
	}

	if b.Campuses != nil {
		c := campusesToDomain(*b.Campuses)
		in.Campuses = &c
	}

	if b.Status != nil {
		s := domain.Status(*b.Status)
		in.Status = &s
	}

	if b.Details != nil {
		d := detailsToDomain(*b.Details)
		in.Details = &d
	}

	return in
}

func (r *FilterUniversityRequest) ToInput() port.ListFilter {
	f := port.ListFilter{
		Search:         r.Search,
		CountryISO:     r.CountryISO,
		EducationLevel: r.EducationLevel,
		State:          r.State,
		City:           r.City,
		OwnershipType:  r.OwnershipType,
		Page:           r.Page,
		PageSize:       r.PageSize,
	}

	switch strings.ToLower(r.IsAsterconsult) {
	case "true":
		t := true
		f.IsAsterconsult = &t

	case "false":
		t := false
		f.IsAsterconsult = &t
	}

	return f
}

// ---------- domain -> responses ----------

func (r *UniversityResponse) FromModel(u *domain.University) {
	*r = UniversityResponse{
		ID:                          u.ID,
		Slug:                        u.Slug,
		Name:                        u.Name,
		CountryISO:                  u.CountryISO,
		Status:                      string(u.Status),
		IsVerified:                  u.IsVerified,
		IsAsterconsult:              u.IsAsterconsult,
		CreatedByEnterpriseID:       u.CreatedByEnterpriseID,
		CreatedByEnterpriseName:     u.CreatedByEnterpriseName,
		LogoURL:                     u.LogoURL,
		Website:                     u.Website,
		BasicDescription:            u.BasicDescription,
		Email:                       u.Email,
		Location:                    u.Location,
		State:                       u.State,
		InstitutionServiceCountryID: u.InstitutionServiceCountryID,
		InstitutionID:               u.InstitutionID,
		DefaultDuration:             u.DefaultDuration,
		DefaultStayBackDuration:     u.DefaultStayBackDuration,
		EducationLevels:             nonNilStrings(u.EducationLevels),
		Campuses:                    campusesToPayload(u.Campuses),
		UniversityInfo:              u.UniversityInfo,
		Properties:                  u.Properties,
		Details:                     detailsToPayload(u.Details),
		CreatedAt:                   u.CreatedAt,
		UpdatedAt:                   u.UpdatedAt,
		UpdatedVersion:              u.UpdatedVersion,
	}
}

func (r *UniversitySummaryResponse) FromModel(u *domain.University) {
	*r = UniversitySummaryResponse{
		ID:                      u.ID,
		Slug:                    u.Slug,
		Name:                    u.Name,
		CountryISO:              u.CountryISO,
		CreatedByEnterpriseID:   u.CreatedByEnterpriseID,
		CreatedByEnterpriseName: u.CreatedByEnterpriseName,
		Status:                  string(u.Status),
		IsVerified:              u.IsVerified,
		IsAsterconsult:          u.IsAsterconsult,
		LogoURL:                 u.LogoURL,
		Website:                 u.Website,
		EducationLevels:         nonNilStrings(u.EducationLevels),
		OwnershipType:           u.Details.OwnershipType,
		CreatedAt:               u.CreatedAt,
		UpdatedVersion:          u.UpdatedVersion,
	}
}

func toFilterResponse(r *FilterUniversityResponse, res *port.ListResult) {
	items := make([]UniversitySummaryResponse, len(res.Items))

	for i := range res.Items {
		items[i].FromModel(&res.Items[i])
	}

	*r = FilterUniversityResponse{
		Items:    items,
		Total:    res.Total,
		Page:     res.Page,
		PageSize: res.PageSize,
	}
}

// ---------- small converters ----------

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}

	return s
}

func campusesToDomain(in []CampusPayload) []domain.Campus {
	out := make([]domain.Campus, 0, len(in))

	for _, c := range in {
		out = append(out, domain.Campus{
			Name:   c.Name,
			IsMain: c.IsMain,
			State:  c.State,
			City:   c.City,
			Area:   c.Area,
		})
	}

	return out
}

func campusesToPayload(in []domain.Campus) []CampusPayload {
	out := make([]CampusPayload, 0, len(in))

	for _, c := range in {
		out = append(out, CampusPayload{
			Name:   c.Name,
			IsMain: c.IsMain,
			State:  c.State,
			City:   c.City,
			Area:   c.Area,
		})
	}

	return out
}

func detailsToDomain(d EnterpriseDetailsPayload) domain.EnterpriseDetails {
	return domain.EnterpriseDetails{
		OwnershipType:          d.OwnershipType,
		AgreementType:          d.AgreementType,
		MarqueeStatus:          d.MarqueeStatus,
		IsPublishToProviderHub: d.IsPublishToProviderHub,
		Indirect:               d.Indirect,
		DirectContract:         d.DirectContract,
		AgreementDetails:       d.AgreementDetails,
		MarqueeDetails:         d.MarqueeDetails,
		Requirements:           d.Requirements,
		EnglishRequirements:    d.EnglishRequirements,
		FinancialRequirements:  d.FinancialRequirements,
		KeyDates:               d.KeyDates,
		Resources:              d.Resources,
		CounsellingTerritories: d.CounsellingTerritories,
		Contacts:               d.Contacts,
		Admission:              d.Admission,
		Intakes:                d.Intakes,
		Profile:                d.Profile,
		Contract:               d.Contract,
		Documents:              d.Documents,
	}
}

func detailsToPayload(d domain.EnterpriseDetails) EnterpriseDetailsPayload {
	return EnterpriseDetailsPayload{
		OwnershipType:          d.OwnershipType,
		AgreementType:          d.AgreementType,
		MarqueeStatus:          d.MarqueeStatus,
		IsPublishToProviderHub: d.IsPublishToProviderHub,
		Indirect:               d.Indirect,
		DirectContract:         d.DirectContract,
		AgreementDetails:       d.AgreementDetails,
		MarqueeDetails:         d.MarqueeDetails,
		Requirements:           d.Requirements,
		EnglishRequirements:    d.EnglishRequirements,
		FinancialRequirements:  d.FinancialRequirements,
		KeyDates:               d.KeyDates,
		Resources:              d.Resources,
		CounsellingTerritories: d.CounsellingTerritories,
		Contacts:               d.Contacts,
		Admission:              d.Admission,
		Intakes:                d.Intakes,
		Profile:                d.Profile,
		Contract:               d.Contract,
		Documents:              d.Documents,
	}
}
