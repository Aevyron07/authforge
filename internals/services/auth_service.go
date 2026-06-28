package services

import (
	"authforge/internals/errs"
	"authforge/internals/models"
	"authforge/internals/repositories"
	"authforge/internals/utils"
	"context"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepo *repositories.UserRepo
	SessionRepo *repositories.SessionRepo
	RateLimitRepo *repositories.RateLimitRepo
	VerificationRepo *repositories.VerificationRepo
	ResetPasswordRepo *repositories.ResetPasswordRepo
}

func NewAuthService(userRepo *repositories.UserRepo, sessionRepo *repositories.SessionRepo, rateLimitRepo *repositories.RateLimitRepo,
	verificationRepo *repositories.VerificationRepo, resetPasswordRepo *repositories.ResetPasswordRepo) *AuthService {
	return &AuthService{
		UserRepo: userRepo,
		SessionRepo: sessionRepo,
		RateLimitRepo: rateLimitRepo,
		VerificationRepo: verificationRepo,
		ResetPasswordRepo: resetPasswordRepo,
	}
}

func (s *AuthService)RegisterUser(ctx context.Context, email string, password string) error {
	ve:= utils.ValidateEmail(email)
	if(ve!=nil){
		return ve
	}
	exists, err := s.UserRepo.ExistsByEmail(ctx,email)

	if err != nil {
		return err
	}

	if exists {
		return errs.ErrEmailAlreadyExists
	}
	vp:= utils.ValidatePassword(password)
	if vp!= nil {
		return vp
	}
	hashed ,err:= utils.HashPassword(password)

	if err != nil{
		return err
	}
	userId,err:= s.UserRepo.CreateUser(ctx, &models.User{
		Email: email,
		PasswordHash: hashed,
	})
	if err!=nil {
		return err
	}
	token := uuid.NewString()

	err = s.VerificationRepo.CreateVerificationToken(ctx,token,userId)
	fmt.Printf(
	"Verification Link: http://localhost:8080/auth/verify-email?token=%s\n",
	token,
)

	if err!=nil {
		return err
	}
	return nil
}

func (s *AuthService) LoginUser(ctx context.Context,email string,password string,ip string) (string,string,error ){

	user, err := s.UserRepo.GetUserByEmail(ctx,email,)

	if err != nil {
		return "","",errs.ErrInvalidCredentials
	}
	emailAttempts, err :=s.RateLimitRepo.GetEmailAttempts(ctx,email)

	if err != nil {
		return "", "", err
	}

	ipAttempts, err :=s.RateLimitRepo.GetIPAttempts(ctx,ip)

	if err != nil {
		return "", "", err
	}

	if emailAttempts >= 5 {
		return "", "", errs.ErrTooManyAttempts
		
	}

	if ipAttempts >= 20 {
		return "", "", errs.ErrTooManyAttempts
	}
	err =  bcrypt.CompareHashAndPassword([]byte(user.PasswordHash),[]byte(password))

	if err != nil {
		_ = s.RateLimitRepo.IncrementEmailAttempts(ctx,email)

		_ = s.RateLimitRepo.IncrementIPAttempts(ctx,ip)

		return "","",errs.ErrInvalidCredentials
	}

	_ = s.RateLimitRepo.ResetEmailAttempts(ctx,email)

	_ = s.RateLimitRepo.ResetIPAttempts(ctx,ip)

	accessToken,err := utils.GenerateToken(user.ID,user.Email)
	refreshToken := utils.GenerateRefreshToken()

	if err!= nil {
		return "","", err
	}
	err = s.SessionRepo.CreateSession(ctx,refreshToken,user.ID)
	if err!= nil {
		return "","", err
	}
	return accessToken,refreshToken,nil
}

func (s *AuthService) LogoutUser(ctx context.Context,refreshToken string,) error {

	err := s.SessionRepo.DeleteSession(ctx, refreshToken)

	if err != nil {
		return errs.ErrInvalidRefreshToken
	}

	return nil
}

func (s *AuthService) RefreshAccessToken(ctx context.Context,oldRefreshToken string,) (string, string , error) {
	userID, err := s.SessionRepo.GetUserIDByRefreshToken(ctx,oldRefreshToken)

	if err != nil {
		return "","", errs.ErrInvalidRefreshToken
	}

	user, err := s.UserRepo.GetUserById(ctx,userID)
	if err != nil {
		return "","", err
	}

	err = s.SessionRepo.DeleteSession(ctx,oldRefreshToken,)
	if err != nil {
		return "", "", err
	}

	accessToken, err := utils.GenerateToken(user.ID,user.Email)
	newRefreshToken := utils.GenerateRefreshToken()
	if err != nil {
		return "","", err
	}

	err = s.SessionRepo.CreateSession(ctx,newRefreshToken,user.ID,)

	if err != nil {
		return "", "", err
	}


	return accessToken,newRefreshToken ,nil


}

func (s *AuthService) VerifyEmail(ctx context.Context,token string) error {

	userID, err := s.VerificationRepo.GetUserIDByToken(ctx,token)

	if err != nil {
		return errs.ErrInvalidVerificationToken
	}

	err = s.UserRepo.UpdateEmailVerified(ctx,userID)

	if err != nil {
		return err
	}

	err = s.VerificationRepo.DeleteVerificationToken(ctx,token)

	if err != nil {
		return err
	}

	return nil
}

func (s *AuthService) ForgotPassword(ctx context.Context,email string) error {

	user, err := s.UserRepo.GetUserByEmail(ctx,email)

	// returns nil cause prevent that attack of knowing whether mail exist or not
	if err != nil {
		return nil
	}

	token:= uuid.NewString()

	err = s.ResetPasswordRepo.CreateResetToken(ctx,token,user.ID)

	if err != nil {
		return err
	}
	// fmt.Printf("Password Reset Link: http://localhost:8080/auth/reset-password?token=%s\n",token)

	return nil

}

func (s *AuthService) ResetPassword(ctx context.Context,token string,password string) error {

	userID, err := s.ResetPasswordRepo.GetUserIDByToken(ctx,token)

	if err != nil {
		return errs.ErrInvalidResetToken
	}

	err = utils.ValidatePassword(password)

	if err != nil {
		return err
	}

	hashedPassword, err := utils.HashPassword(password)

	if err != nil {
		return err
	}

	err = s.UserRepo.UpdatePassword(ctx,userID,hashedPassword)

	if err != nil {
		return err
	}

	err = s.ResetPasswordRepo.DeleteResetToken(ctx,token)

	if err != nil {
		return err
	}

	return nil
}