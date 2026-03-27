package handlers

import (
	"errors"
	"net/http"
	"url-shorting/internal/middleware"
	"url-shorting/internal/models"
	"url-shorting/internal/service"

	"github.com/gin-gonic/gin"
)

type ShortenerHandler struct {
	urlService service.URLService
}

func NewShortenerHandler(urlService service.URLService) *ShortenerHandler {
	return &ShortenerHandler{
		urlService: urlService,
	}
}

// Shorten godoc
// @Summary      Сократить URL
// @Description  Принимает длинный URL и возвращает короткую ссылку
// @Tags         urls
// @Accept       json
// @Produce      json
// @Param        request body models.ShortenRequest true "URL для сокращения"
// @Success      201 {object} models.ShortenResponse
// @Failure      400 {object} models.ErrorResponse
// @Failure      409 {object} models.ErrorResponse
// @Failure      500 {object} models.ErrorResponse
// @Router       /shorten [post]
func (h *ShortenerHandler) Shorten(c *gin.Context)  {
	requestID := middleware.GetRequestID(c)

	var req models.ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:     "Invalid request body: " + err.Error(),
			Code:      http.StatusBadRequest,
			RequestID: requestID,
		})
	}

	resp, err := h.urlService.ShortenURL(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrFailedToGenerateUniqueCode) {
			c.JSON(http.StatusConflict, models.ErrorResponse{
				Error: service.ErrFailedToGenerateUniqueCode.Error(),
				Code: http.StatusConflict,
				RequestID: requestID,
			})
		}

		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:     "Internal server error",
			Code:      http.StatusInternalServerError,
			RequestID: requestID,
		})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// Redirect godoc
// @Summary      Перейти по короткой ссылке
// @Description  Перенаправляет на оригинальный URL по короткому коду
// @Tags         urls
// @Produce      plain
// @Param        code path string true "Короткий код"
// @Success      301
// @Failure      404 {object} models.ErrorResponse
// @Failure      500 {object} models.ErrorResponse
// @Router       /{code} [get]
func (h *ShortenerHandler) Redirect(c *gin.Context) {
	code := c.Param("code")
	requestID := middleware.GetRequestID(c)

	originalURL, err := h.urlService.GetOriginalURL(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error: "ShortNotFound",
			Code: http.StatusNotFound,
			RequestID: requestID,
		})
		return
	}

	c.Redirect(http.StatusMovedPermanently, originalURL)
}