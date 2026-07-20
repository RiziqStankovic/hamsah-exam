package identity

import "context"

type OTPDelivery interface {
	SendOTP(ctx context.Context, email, fullName, purpose, code string) error
}
