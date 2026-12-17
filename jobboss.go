package jobboss

import (
	"context"
	"net/url"
	"time"

	internal "github.com/Depth8064/go-jobboss2-api/internal/jobboss"
)

// Public type aliases re-exported from internal implementation.
type (
	Config                       = internal.Config
	OnPremisesCredentials        = internal.OnPremisesCredentials
	Client                       = internal.Client
	TokenResponse                = internal.TokenResponse
	APIError                     = internal.APIError
	UpdateResult                 = internal.UpdateResult
	FilterOp                     = internal.FilterOp
	DeviceCredentialType         = internal.DeviceCredentialType
	DeviceCreateModel            = internal.DeviceCreateModel
	DeviceCreateResponse         = internal.DeviceCreateResponse
	DeviceActivateRequestModel   = internal.DeviceActivateRequestModel
	DeviceCredentialModel        = internal.DeviceCredentialModel
	DeviceActivatedResponse      = internal.DeviceActivatedResponse
	Customer                     = internal.Customer
	CustomerCreate               = internal.CustomerCreate
	CustomerUpdate               = internal.CustomerUpdate
	CustomerReturn               = internal.CustomerReturn
	CustomerReturnLineItem       = internal.CustomerReturnLineItem
	CustomerReturnRelease        = internal.CustomerReturnRelease
	Order                        = internal.Order
	OrderCreate                  = internal.OrderCreate
	OrderUpdate                  = internal.OrderUpdate
	OrderLineItem                = internal.OrderLineItem
	OrderLineItemCreate          = internal.OrderLineItemCreate
	OrderRouting                 = internal.OrderRouting
	OrderRoutingCreate           = internal.OrderRoutingCreate
	Release                      = internal.Release
	ReleaseCreate                = internal.ReleaseCreate
	ARInvoiceDetail              = internal.ARInvoiceDetail
	ARInvoice                    = internal.ARInvoice
	AttendanceTicketDetail       = internal.AttendanceTicketDetail
	AttendanceTicketDetailCreate = internal.AttendanceTicketDetailCreate
	AttendanceTicketDetailUpdate = internal.AttendanceTicketDetailUpdate
	AttendanceTicket             = internal.AttendanceTicket
	AttendanceTicketCreate       = internal.AttendanceTicketCreate
	BinLocation                  = internal.BinLocation
	Company                      = internal.Company
	CompanyCalendar              = internal.CompanyCalendar
	Contact                      = internal.Contact
	ContactCreate                = internal.ContactCreate
	ContactUpdate                = internal.ContactUpdate
	CorrectiveAction             = internal.CorrectiveAction
	CurrencyCode                 = internal.CurrencyCode
	Department                   = internal.Department
	DocumentControl              = internal.DocumentControl
	DocumentHistory              = internal.DocumentHistory
	DocumentReview               = internal.DocumentReview
	EmployeeTraining             = internal.EmployeeTraining
	Employee                     = internal.Employee
	EmployeeUpdate               = internal.EmployeeUpdate
	Estimate                     = internal.Estimate
	EstimateCreate               = internal.EstimateCreate
	EstimateUpdate               = internal.EstimateUpdate
	Feedback                     = internal.Feedback
	GLCode                       = internal.GLCode
	OAuth2ExchangeRequest        = internal.OAuth2ExchangeRequest
	OAuth2ExchangeResponse       = internal.OAuth2ExchangeResponse
	ECIAPSAuthenticateRequest    = internal.ECIAPSAuthenticateRequest
	ECIAPSAuthenticateResponse   = internal.ECIAPSAuthenticateResponse
	ECIAPSScheduleItem           = internal.ECIAPSScheduleItem
	JobMaterial                  = internal.JobMaterial
	JobRequirement               = internal.JobRequirement
	Material                     = internal.Material
	Routing                      = internal.Routing
	ToolingMaintenance           = internal.ToolingMaintenance
	UserLabel                    = internal.UserLabel
	UserTransaction              = internal.UserTransaction
	NonConformance               = internal.NonConformance
	OperationCode                = internal.OperationCode
	PackingList                  = internal.PackingList
	PackingListLineItem          = internal.PackingListLineItem
	ProblemResponse              = internal.ProblemResponse
	ProductCode                  = internal.ProductCode
	PurchaseOrder                = internal.PurchaseOrder
	PurchaseOrderLineItem        = internal.PurchaseOrderLineItem
	PurchaseOrderRelease         = internal.PurchaseOrderRelease
	Quote                        = internal.Quote
	QuoteLineItem                = internal.QuoteLineItem
	ReasonCode                   = internal.ReasonCode
	ReportRequest                = internal.ReportRequest
	ReportStatus                 = internal.ReportStatus
	Salesperson                  = internal.Salesperson
	ShippingAddress              = internal.ShippingAddress
	ShopViewAuthenticateRequest  = internal.ShopViewAuthenticateRequest
	ShopViewAuthenticateResponse = internal.ShopViewAuthenticateResponse
	ShopViewFilter               = internal.ShopViewFilter
	ShopViewJob                  = internal.ShopViewJob
	ShopViewGridOption           = internal.ShopViewGridOption
	ShopViewKPIDefinition        = internal.ShopViewKPIDefinition
	ShopViewKPIValue             = internal.ShopViewKPIValue
	ShopViewResetResponse        = internal.ShopViewResetResponse
	TaxCode                      = internal.TaxCode
	Term                         = internal.Term
	TimeTicket                   = internal.TimeTicket
	TimeTicketDetail             = internal.TimeTicketDetail
	Vendor                       = internal.Vendor
	VendorReturn                 = internal.VendorReturn
	VendorReturnLineItem         = internal.VendorReturnLineItem
	VendorReturnRelease          = internal.VendorReturnRelease
	WorkCenter                   = internal.WorkCenter
	WorkCenterMaintenance        = internal.WorkCenterMaintenance
)

// ListResponse and SingleResponse are type aliases for the internal envelope
// types, ensuring callers and *Client method signatures share the same types.
type ListResponse[T any] = internal.ListResponse[T]
type SingleResponse[T any] = internal.SingleResponse[T]

const (
	DefaultTake = internal.DefaultTake
	MaxTake     = internal.MaxTake

	FilterEqual            = internal.FilterEqual
	FilterNotEqual         = internal.FilterNotEqual
	FilterGreaterThan      = internal.FilterGreaterThan
	FilterGreaterThanEqual = internal.FilterGreaterThanEqual
	FilterLessThan         = internal.FilterLessThan
	FilterLessThanEqual    = internal.FilterLessThanEqual
	FilterIn               = internal.FilterIn
	FilterNotIn            = internal.FilterNotIn
	FilterNull             = internal.FilterNull

	DeviceCredentialNone           = internal.DeviceCredentialNone
	DeviceCredentialToken          = internal.DeviceCredentialToken
	DeviceCredentialSecret         = internal.DeviceCredentialSecret
	DeviceCredentialTokenAndSecret = internal.DeviceCredentialTokenAndSecret
)

func NewClient(cfg Config) *Client { return internal.NewClient(cfg) }

func NewOnPremisesClient(cfg Config, credentials OnPremisesCredentials) (*Client, error) {
	return internal.NewOnPremisesClient(cfg, credentials)
}

func RegisterOnPremises(ctx context.Context, cfg Config, credentials OnPremisesCredentials, password string) (string, error) {
	return internal.RegisterOnPremises(ctx, cfg, credentials, password)
}

func NewQuery() url.Values { return internal.NewQuery() }

func ApplyPaging(q url.Values, take, skip int) url.Values { return internal.ApplyPaging(q, take, skip) }

func ApplyFields(q url.Values, fields ...string) url.Values {
	return internal.ApplyFields(q, fields...)
}

func ApplySort(q url.Values, expressions ...string) url.Values {
	return internal.ApplySort(q, expressions...)
}

func ApplyFilter(q url.Values, field string, op FilterOp, value string) url.Values {
	return internal.ApplyFilter(q, field, op, value)
}

func ApplyInFilter(q url.Values, field string, values ...string) url.Values {
	return internal.ApplyInFilter(q, field, values...)
}

func FormatUTCDate(t time.Time) string { return internal.FormatUTCDate(t) }

func FormatUTCDateTime(t time.Time) string { return internal.FormatUTCDateTime(t) }

func GetJSON[T any](ctx context.Context, c *Client, endpoint string, query url.Values) (T, error) {
	return internal.GetJSON[T](ctx, c, endpoint, query)
}

func PostJSON[Req any, Resp any](ctx context.Context, c *Client, endpoint string, payload Req) (Resp, error) {
	return internal.PostJSON[Req, Resp](ctx, c, endpoint, payload)
}

func PatchJSON[Req any, Resp any](ctx context.Context, c *Client, endpoint string, payload Req) (Resp, error) {
	return internal.PatchJSON[Req, Resp](ctx, c, endpoint, payload)
}

func PatchNoContentJSON[Req any](ctx context.Context, c *Client, endpoint string, payload Req) (UpdateResult, error) {
	return internal.PatchNoContentJSON[Req](ctx, c, endpoint, payload)
}
