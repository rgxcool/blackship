package privateuniversity

import (
	"context"

	"common"
	port "directory/port/university_port"
	"mapper/rest_mapper"
	"models"
)

type Controller struct {
	svc port.UniversityUsecase
}

func newUniversityOutput(u *models.University) *common.Response[rest_mapper.UniversityResponse] {
	var r rest_mapper.UniversityResponse
	r.FromModel(u)
	return common.OK(r)
}

func (h *Controller) HandleCreateUniversity(ctx context.Context, in *common.EnterpriseRequest[rest_mapper.CreateUniversityPayload]) (*common.Response[rest_mapper.UniversityResponse], error) {
	u, err := h.svc.Create(ctx, toCreateInput(in))
	if err != nil {
		return nil, err
	}
	return newUniversityOutput(u), nil
}

func (h *Controller) HandleUpdateUniversity(ctx context.Context, in *common.EnterpriseRequest[rest_mapper.UpdateUniversityPayload]) (*common.Response[rest_mapper.UniversityResponse], error) {
	u, err := h.svc.Update(ctx, toUpdateInput(in))
	if err != nil {
		return nil, err
	}
	return newUniversityOutput(u), nil
}

func (h *Controller) HandleDeleteUniversity(ctx context.Context, in *common.EnterpriseRequest[rest_mapper.DeleteUniversityByIDPayload]) (*common.Response[common.Empty], error) {
	if err := h.svc.Delete(ctx, in.EnterpriseID, in.Body.ID); err != nil {
		return nil, err
	}
	return common.OK(common.Empty{}), nil
}

func (h *Controller) HandleGetUniversityByID(ctx context.Context, in *rest_mapper.GetUniversityByIDRequest) (*common.Response[rest_mapper.UniversityResponse], error) {
	u, err := h.svc.Get(ctx, in.EnterpriseID, in.ID)
	if err != nil {
		return nil, err
	}
	return newUniversityOutput(u), nil
}

func (h *Controller) HandleGetUniversityBySlug(ctx context.Context, in *rest_mapper.GetUniversityBySlugRequest) (*common.Response[rest_mapper.UniversityResponse], error) {
	u, err := h.svc.GetBySlug(ctx, in.EnterpriseID, in.Slug)
	if err != nil {
		return nil, err
	}
	if in.DetailsOfOwner && u.CreatedByEnterpriseID != "" && u.CreatedByEnterpriseID != in.EnterpriseID {
		if owned, err := h.svc.GetBySlug(ctx, u.CreatedByEnterpriseID, in.Slug); err == nil {
			u.Details = owned.Details
		}
	}
	return newUniversityOutput(u), nil
}

func (h *Controller) HandleFilterUniversities(ctx context.Context, in *rest_mapper.FilterUniversityRequest) (*common.Response[rest_mapper.FilterUniversityResponse], error) {
	res, err := h.svc.List(ctx, in.EnterpriseID, in.ToInput())
	if err != nil {
		return nil, err
	}
	var r rest_mapper.FilterUniversityResponse
	rest_mapper.ToFilterUniversityResponse(&r, res)
	return common.OK(r), nil
}

func (h *Controller) HandleGetUniversityPartners(ctx context.Context, _ *struct{}) (*common.Response[rest_mapper.UniversityPartnersResponse], error) {
	names, err := h.svc.Partners(ctx)
	if err != nil {
		return nil, err
	}
	return common.OK(rest_mapper.UniversityPartnersResponse{Items: rest_mapper.NonNilStrings(names)}), nil
}

func toCreateInput(r *common.EnterpriseRequest[rest_mapper.CreateUniversityPayload]) port.CreateInput {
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

func toUpdateInput(r *common.EnterpriseRequest[rest_mapper.UpdateUniversityPayload]) port.UpdateInput {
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
		s := models.Status(*b.Status)
		in.Status = &s
	}

	if b.Details != nil {
		d := detailsToDomain(*b.Details)
		in.Details = &d
	}

	return in
}

func campusesToDomain(in []rest_mapper.CampusPayload) []models.Campus {
	out := make([]models.Campus, 0, len(in))

	for _, c := range in {
		out = append(out, models.Campus{
			Name:   c.Name,
			IsMain: c.IsMain,
			State:  c.State,
			City:   c.City,
			Area:   c.Area,
		})
	}

	return out
}

func detailsToDomain(d rest_mapper.EnterpriseDetailsPayload) models.EnterpriseDetails {
	return models.EnterpriseDetails{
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

func NewController(uc port.UniversityUsecase) *Controller {
	return &Controller{svc: uc}
}
