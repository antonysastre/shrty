package service

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"shrty/internal/config"
	"shrty/internal/model"
	"shrty/internal/repository"
	"shrty/internal/shortener"
)

var (
	ErrInvalidURL          = errors.New("invalid url")
	ErrURLTooLong          = errors.New("url exceeds maximum length")
	ErrInvalidProtocol     = errors.New("invalid protocol - only http and https allowed")
	ErrPrivateIP           = errors.New("url cannot point to private or internal ip addresses")
	ErrReservedPath        = errors.New("short code conflicts with reserved path")
	ErrInvalidShortCode    = errors.New("invalid short code format")
	ErrURLNotFound         = errors.New("url not found")
)

type URLService struct {
	repo      *repository.URLRepository
	generator *shortener.Generator
	config    *config.Config
}

func New(repo *repository.URLRepository, cfg *config.Config) *URLService {
	return &URLService{
		repo:      repo,
		generator: shortener.NewGenerator(),
		config:    cfg,
	}
}

func (s *URLService) CreateURL(req *model.CreateURLRequest) (*model.URL, error) {
	if err := s.validateURL(req.LongURL); err != nil {
		return nil, err
	}

	var shortCode string
	if req.ShortCode != nil && *req.ShortCode != "" {
		shortCode = *req.ShortCode
		if err := s.validateShortCode(shortCode); err != nil {
			return nil, err
		}
		if s.repo.Exists(shortCode) {
			return nil, repository.ErrCodeExists
		}
	} else {
		var err error
		shortCode, err = s.generator.Generate(s.repo.Exists)
		if err != nil {
			return nil, fmt.Errorf("failed to generate short code: %w", err)
		}
	}

	urlModel := &model.URL{
		ShortCode: shortCode,
		LongURL:   req.LongURL,
		ExpiresAt: req.ExpiresAt,
	}

	if err := s.repo.Create(urlModel); err != nil {
		return nil, err
	}

	return urlModel, nil
}

func (s *URLService) GetURL(shortCode string) (*model.URL, error) {
	if err := s.generator.ValidateShortCode(shortCode); err != nil {
		return nil, ErrInvalidShortCode
	}

	url, err := s.repo.GetByShortCode(shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			return nil, ErrURLNotFound
		}
		return nil, err
	}

	if url.ExpiresAt != nil && url.ExpiresAt.Before(time.Now()) {
		return nil, ErrURLNotFound
	}

	return url, nil
}

func (s *URLService) UpdateURL(shortCode string, req *model.UpdateURLRequest) (*model.URL, error) {
	if err := s.generator.ValidateShortCode(shortCode); err != nil {
		return nil, ErrInvalidShortCode
	}

	urlModel, err := s.repo.GetByShortCode(shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			return nil, ErrURLNotFound
		}
		return nil, err
	}

	if req.LongURL != "" {
		if err := s.validateURL(req.LongURL); err != nil {
			return nil, err
		}
		urlModel.LongURL = req.LongURL
	}

	if req.ExpiresAt != nil {
		urlModel.ExpiresAt = req.ExpiresAt
	}

	if err := s.repo.Update(urlModel); err != nil {
		return nil, err
	}

	return urlModel, nil
}

func (s *URLService) DeleteURL(shortCode string) error {
	if err := s.generator.ValidateShortCode(shortCode); err != nil {
		return ErrInvalidShortCode
	}

	if err := s.repo.Delete(shortCode); err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			return ErrURLNotFound
		}
		return err
	}

	return nil
}

func (s *URLService) GetStats(shortCode string) (*model.URLStats, error) {
	if err := s.generator.ValidateShortCode(shortCode); err != nil {
		return nil, ErrInvalidShortCode
	}

	urlModel, err := s.repo.GetByShortCode(shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			return nil, ErrURLNotFound
		}
		return nil, err
	}

	return &model.URLStats{
		ShortCode:  urlModel.ShortCode,
		LongURL:    urlModel.LongURL,
		ClickCount: urlModel.ClickCount,
		CreatedAt:  urlModel.CreatedAt,
		ExpiresAt:  urlModel.ExpiresAt,
	}, nil
}

func (s *URLService) ListURLs(page, pageSize int) (*model.URLListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	urls, total, err := s.repo.List(page, pageSize)
	if err != nil {
		return nil, err
	}

	return &model.URLListResponse{
		URLs:     urls,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *URLService) IncrementClick(shortCode string) error {
	return s.repo.IncrementClickCount(shortCode)
}

func (s *URLService) validateURL(rawURL string) error {
	if rawURL == "" {
		return ErrInvalidURL
	}

	if len(rawURL) > s.config.Security.MaxURLLength {
		return ErrURLTooLong
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ErrInvalidURL
	}

	if parsed.Scheme == "" || !s.config.IsValidProtocol(parsed.Scheme) {
		return ErrInvalidProtocol
	}

	if parsed.Host == "" {
		return ErrInvalidURL
	}

	if err := s.validateNoPrivateIP(parsed.Host); err != nil {
		return err
	}

	return nil
}

func (s *URLService) validateNoPrivateIP(host string) error {
	host = strings.TrimPrefix(host, "[")

	host, _, _ = strings.Cut(host, "]")

	if strings.ToLower(host) == "localhost" {
		return ErrPrivateIP
	}

	hostPort := strings.Split(host, ":")
	host = hostPort[0]

	ip := net.ParseIP(host)
	if ip == nil {
		ips, err := net.LookupIP(host)
		if err != nil {
			return nil
		}

		for _, resolvedIP := range ips {
			if isPrivateOrReservedIP(resolvedIP) {
				return ErrPrivateIP
			}
		}
		return nil
	}

	if isPrivateOrReservedIP(ip) {
		return ErrPrivateIP
	}

	return nil
}

func isPrivateOrReservedIP(ip net.IP) bool {
	privateBlocks := []string{
		"127.0.0.0/8",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"169.254.0.0/16",
		"fc00::/7",
		"fe80::/10",
	}

	for _, block := range privateBlocks {
		_, cidr, _ := net.ParseCIDR(block)
		if cidr.Contains(ip) {
			return true
		}
	}

	return false
}

func (s *URLService) validateShortCode(code string) error {
	if s.config.IsReservedPath(code) {
		return ErrReservedPath
	}

	if err := s.generator.ValidateShortCode(code); err != nil {
		return ErrInvalidShortCode
	}

	return nil
}
