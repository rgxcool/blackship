package common

type EnterpriseHeader struct {
	EnterpriseID string `header:"X-Enterprise-ID" maxLength:"16" doc:"Calling company's ID"`
}

type RequiredEnterpriseHeader struct {
	EnterpriseID string `header:"X-Enterprise-ID" required:"true" minLength:"1" maxLength:"16" doc:"Calling company's ID"`
}

type Request[T any] struct {
	EnterpriseHeader
	Body T
}

type EnterpriseRequest[T any] struct {
	RequiredEnterpriseHeader
	Body T
}

type RequestWithIDPathOnly struct {
	EnterpriseHeader
	ID string `path:"id" maxLength:"16"`
}

type RequestWithIDPath[T any] struct {
	EnterpriseHeader
	ID   string `path:"id" maxLength:"16"`
	Body T
}
