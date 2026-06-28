package handlers

import (
	"authforge/internals/response"
	"authforge/internals/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	AuthService *services.AuthService
}

func NewAuthHandler(s *services.AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: s,
	}
}

type RegisterReq struct {
	Email    string  `json:"email"`
	Password string  `json:"password"`
}
func (h *AuthHandler) Register (c *gin.Context) {
	var req RegisterReq
	if err:= c.ShouldBindJSON(&req) ; err != nil{
		c.JSON(http.StatusBadRequest,gin.H{
			"error":err.Error(),
		})
		return
	}
	err:= h.AuthService.RegisterUser(c.Request.Context(),req.Email, req.Password)
	if err != nil {
		response.HandleError(c,err)
		return
	}
	c.JSON(http.StatusCreated,gin.H{
		"message":"user created",
	})
}
type LoginReq struct {
    Email    string `json:"email"`
    Password string `json:"password"`	
}
func (h *AuthHandler) Login (c *gin.Context) {
	var req LoginReq

	if err:= c.ShouldBindJSON(&req) ; err != nil{
		c.JSON(http.StatusBadRequest,gin.H{
			"error":err.Error(),
		})
		return
	}
	ip := c.ClientIP()
	accessToken, refreshToken,stuff:=  h.AuthService.LoginUser(c.Request.Context(),req.Email, req.Password,ip) ; 
	if stuff != nil {
		response.HandleError(c,stuff)
		return
	}
	response.Success(c,http.StatusOK,"login succesful",gin.H{
		"access_token": accessToken,
		"refresh_token": refreshToken,
	},)
}
func (h *AuthHandler) Logout(c *gin.Context,) {
	var req RefreshRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	err := h.AuthService.LogoutUser(c.Request.Context(),req.RefreshToken)

	if err != nil {
		response.HandleError(c,err)
	}

	response.Success(c,http.StatusOK,"logged out",nil)
}
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) Refresh(c *gin.Context,) {
	var req RefreshRequest

	if err := c.ShouldBindJSON(&req,); err != nil {

		c.JSON(http.StatusBadRequest,gin.H{
				"error": err.Error(),
			},
		)
		return
	}

	accessToken, refreshToken, err :=h.AuthService.RefreshAccessToken(c.Request.Context(),req.RefreshToken,)

	response.HandleError(c,err)

	response.Success(c,http.StatusOK,"token refreshed",gin.H{
			"access_token": accessToken,
			"refresh_token":refreshToken,
		})
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {

	token := c.Query("token")

	if token == "" {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "token required",
			},
		)
		return
	}

	err := h.AuthService.VerifyEmail(c.Request.Context(),token,)

	if err != nil {
		response.HandleError(c,err,)
		return
	}
	response.Success(c,http.StatusOK,"email_verified",nil)

}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {

	var req ForgotPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}

	err := h.AuthService.ForgotPassword(c.Request.Context(),req.Email)

	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c,http.StatusOK,"if the account exists, a reset link has been sent",nil)
	
}

type ResetPasswordRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {

	var req ResetPasswordRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}

	err := h.AuthService.ResetPassword(c.Request.Context(),req.Token,req.Password)

	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c,http.StatusOK, "password reset successful",nil)

}