package response

import (
	"authforge/internals/errs"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleError(c *gin.Context, err error) {
	switch err {

	case errs.ErrInvalidCredentials:
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})

	case errs.ErrEmailAlreadyExists:
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})

	case errs.ErrTooManyAttempts:
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": err.Error(),
		})
	case errs.ErrInvalidToken:
		c.JSON(http.StatusUnauthorized,gin.H{
		"error": err.Error(),
	})
	case errs.ErrInvalidRefreshToken:
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
	case errs.ErrForbidden:
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errs.ErrInvalidInput:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errs.ErrResourceConflict:
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errs.ErrRBACResourceNotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
	}
}