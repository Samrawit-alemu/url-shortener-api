package handler

import (
	"net/http"
	usecase "urlshortener/Usecase"

	"github.com/gin-gonic/gin"
)

type URLHandler struct {
	urlUsecase usecase.IURLUsecase
}

func NewURLHandler(usecase usecase.IURLUsecase) *URLHandler {
	return &URLHandler{
		urlUsecase: usecase,
	}
}

type CreateShortLinkRequest struct {
	URL string `json:"url" binding:"required,url"`
}

func (h *URLHandler) CreateShortLink(c *gin.Context) {

	var req CreateShortLinkRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newLink, err := h.urlUsecase.CreateShortLink(c.Request.Context(), req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	shortURL := "http://localhost:8080/" + newLink.ShortCode
	c.JSON(http.StatusCreated, gin.H{"short_url": shortURL})
}

func (h *URLHandler) RedirectShortLink(c *gin.Context) {
	shortcode := c.Param("shortcode")
	originalURL, err := h.urlUsecase.FindAndProcessShortLink(c.Request.Context(), shortcode)

	if err != nil {
		if err.Error() == "short link not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "an unexpectd error occured"})
		}

		return
	}
	c.Redirect(http.StatusFound, originalURL)
}
