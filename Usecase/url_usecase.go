package usecase

// Interface -> Struct -> Constructor-function -> Implementation
import (
	"context"
	"errors"
	"log"
	"time"

	// "unique"
	domain "urlshortener/Domain"
	"urlshortener/Infrastructure/mongodb"
	"urlshortener/Infrastructure/utils"
)

// Interface in the usecase used by handlers
type IURLUsecase interface {
	CreateShortLink(ctx context.Context, originalURL string) (*domain.ShortLink, error)
	// find and return the original URL and the count is as a side work
	FindAndProcessShortLink(ctx context.Context, short_code string) (string, error)
}

// core of dependency injection
type URLUsecase struct { // where the usecase communicate with the repo
	urlRepo mongodb.IURLRepository
}

// perform dependency injection
func NewURLUsecase(repo mongodb.IURLRepository) IURLUsecase {
	return &URLUsecase{
		urlRepo: repo,
	}
}

func (uc *URLUsecase) CreateShortLink(ctx context.Context, originalURL string) (*domain.ShortLink, error) {

	// 1. Validation
	if !utils.IsValidURL(originalURL) {
		return nil, errors.New("invalid url format")
	}

	var shortcode string
	var err error

	// try upto 5 times to find a unique code
	for i := 0; i < 5; i++ {
		shortcode, err = utils.GenerateShortCode()

		if err != nil {
			return nil, errors.New("failed to generate short code")
		}

		// uniqueness check
		existingLink, err := uc.urlRepo.FindByShortCode(ctx, shortcode)

		if err != nil {
			return nil, errors.New("db error while checking for short code")
		}

		if existingLink == nil {
			break
		}

		log.Println("collision occur, Retrying")
	}

	if shortcode == "" {
		return nil, errors.New("couldn't create a unique short link after multiple attempts")
	}
	// 2. Assembly and Saving
	linkToSave := &domain.ShortLink{
		OriginalURL: originalURL,
		ShortCode:   shortcode,
		CreatedAt:   time.Now(),
		CountClick:  0,
	}
	return uc.urlRepo.Create(ctx, linkToSave)
}

func (uc *URLUsecase) FindAndProcessShortLink(ctx context.Context, shortcode string) (string, error) {
	link, err := uc.urlRepo.FindByShortCode(ctx, shortcode)
	if err != nil {
		return "", errors.New("db error")
	}

	if link == nil {
		return "", errors.New("short link not found")
	}

	// Increment the click count in the background using goroutine
	// work in bacground the above FindByShortCode method doesnt wait the count it immediately continue the return statement 
	go func() {
		_ = uc.urlRepo.IncrementClickCount(context.TODO(), shortcode)
	}()

	return link.OriginalURL, nil
}
