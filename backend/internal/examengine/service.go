package examengine

import "context"

type Store interface {
	Catalog(context.Context, string, int, int) (CatalogPage, error)
	Enroll(context.Context, string, string) (CatalogExam, error)
	MarkPaidByGatewayOrderID(context.Context, string) (CatalogExam, error)
	RejectPaymentByGatewayOrderID(context.Context, string) (CatalogExam, error)
	PaymentByGatewayOrderID(context.Context, string) (CatalogExam, error)
	SetPendingGatewayPayment(context.Context, string, string, string, string, string, int64) (CatalogExam, error)
	PublicCatalog(context.Context, string, int, int) (CatalogPage, error)
	Start(context.Context, string, string) (AttemptDetail, error)
	GetAttempt(context.Context, string, string) (AttemptDetail, error)
	SaveAnswers(context.Context, string, string, []byte) error
	Submit(context.Context, string, string) (Attempt, error)
	History(context.Context, string) ([]AttemptHistory, error)
	LogViolation(context.Context, string, string, ViolationInput) (ViolationSummary, error)
	ViolationReports(context.Context, string, string) ([]ViolationReport, error)
	EnsureCertificateForAttempt(context.Context, string) (Certificate, error)
	CertificateByID(context.Context, string, string) (Certificate, error)
	CertificatesByUser(context.Context, string) ([]Certificate, error)
	Certificates(context.Context, string, string) ([]Certificate, error)
	PublicCertificate(context.Context, string) (Certificate, error)
}

type Service struct {
	store Store
}

type PaymentResult struct {
	Exam            CatalogExam `json:"exam"`
	RequiresPayment bool        `json:"requires_payment"`
	RedirectURL     string      `json:"redirect_url,omitempty"`
	Token           string      `json:"token,omitempty"`
}

func NewService(store Store, _ ...int) *Service {
	return &Service{store: store}
}
func (s *Service) Catalog(ctx context.Context, user string, limit, offset int) (CatalogPage, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.store.Catalog(ctx, user, limit, offset)
}
func (s *Service) PublicCatalog(ctx context.Context, search string, limit, offset int) (CatalogPage, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.store.PublicCatalog(ctx, search, limit, offset)
}
func (s *Service) Start(ctx context.Context, examID, user string) (AttemptDetail, error) {
	return s.store.Start(ctx, examID, user)
}
func (s *Service) Enroll(ctx context.Context, examID, user string) (CatalogExam, error) {
	return s.store.Enroll(ctx, examID, user)
}
func (s *Service) SetPendingGatewayPayment(ctx context.Context, examID, user, orderID, token, redirectURL string, amountCents int64) (CatalogExam, error) {
	return s.store.SetPendingGatewayPayment(ctx, examID, user, orderID, token, redirectURL, amountCents)
}
func (s *Service) MarkPaidByGatewayOrderID(ctx context.Context, orderID string) (CatalogExam, error) {
	return s.store.MarkPaidByGatewayOrderID(ctx, orderID)
}
func (s *Service) RejectPaymentByGatewayOrderID(ctx context.Context, orderID string) (CatalogExam, error) {
	return s.store.RejectPaymentByGatewayOrderID(ctx, orderID)
}
func (s *Service) PaymentByGatewayOrderID(ctx context.Context, orderID string) (CatalogExam, error) {
	return s.store.PaymentByGatewayOrderID(ctx, orderID)
}
func (s *Service) GetAttempt(ctx context.Context, id, user string) (AttemptDetail, error) {
	return s.store.GetAttempt(ctx, id, user)
}
func (s *Service) SaveAnswers(ctx context.Context, id, user string, answers []byte) error {
	if len(answers) == 0 {
		answers = []byte("{}")
	}
	return s.store.SaveAnswers(ctx, id, user, answers)
}
func (s *Service) Submit(ctx context.Context, id, user string) (Attempt, error) {
	return s.store.Submit(ctx, id, user)
}
func (s *Service) History(ctx context.Context, user string) ([]AttemptHistory, error) {
	return s.store.History(ctx, user)
}
func (s *Service) LogViolation(ctx context.Context, id, user string, input ViolationInput) (ViolationSummary, error) {
	return s.store.LogViolation(ctx, id, user, input)
}
func (s *Service) ViolationReports(ctx context.Context, userID, role string) ([]ViolationReport, error) {
	return s.store.ViolationReports(ctx, userID, role)
}
func (s *Service) CertificatesByUser(ctx context.Context, user string) ([]Certificate, error) {
	return s.store.CertificatesByUser(ctx, user)
}
func (s *Service) CertificateByID(ctx context.Context, id, user string) (Certificate, error) {
	return s.store.CertificateByID(ctx, id, user)
}
func (s *Service) Certificates(ctx context.Context, viewerID, role string) ([]Certificate, error) {
	return s.store.Certificates(ctx, viewerID, role)
}
func (s *Service) PublicCertificate(ctx context.Context, no string) (Certificate, error) {
	return s.store.PublicCertificate(ctx, no)
}
func (s *Service) EnsureCertificateForAttempt(ctx context.Context, attemptID string) (Certificate, error) {
	return s.store.EnsureCertificateForAttempt(ctx, attemptID)
}
