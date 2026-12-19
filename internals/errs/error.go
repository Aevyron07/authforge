package errs

import ("errors")

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
    ErrEmailAlreadyExists = errors.New("email already exists")
    ErrUnauthorized       = errors.New("unauthorized")
    ErrInvalidToken       = errors.New("invalid token")
    ErrTooManyAttempts    = errors.New("too many login attempts")
    ErrInvalidRefreshToken= errors.New("invalid refresh token")
    ErrInvalidVerificationToken =errors.New("invalid verification token")
    ErrInvalidResetToken  = errors.New("invalid reset token")
    ErrForbidden = errors.New("insufficient permissions")
    ErrInvalidInput = errors.New("invalid input")
    ErrResourceConflict = errors.New("resource already exists")
    ErrRBACResourceNotFound = errors.New("role, permission, or user not found")
)

