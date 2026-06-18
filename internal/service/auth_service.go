package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"payment-gateway-api-optimization-poc/internal/cache"
	"payment-gateway-api-optimization-poc/internal/domain"
	"payment-gateway-api-optimization-poc/internal/repository"
	"payment-gateway-api-optimization-poc/internal/security"
)

type MerchantReader interface {
	GetByClientID(ctx context.Context, clientID string) (*domain.Merchant, error)
}

type AuthService struct {
	merchantRepo  MerchantReader
	merchantCache *cache.MerchantCache
	bruteForce    *cache.BruteForceProtector
	jwtManager    *security.JWTManager
	tokenTTL      time.Duration
}

func NewAuthService(
	merchantRepo MerchantReader,
	merchantCache *cache.MerchantCache,
	bruteForce *cache.BruteForceProtector,
	jwtManager *security.JWTManager,
	tokenTTL time.Duration,
) *AuthService {
	return &AuthService{
		merchantRepo:  merchantRepo,
		merchantCache: merchantCache,
		bruteForce:    bruteForce,
		jwtManager:    jwtManager,
		tokenTTL:      tokenTTL,
	}
}

func (s *AuthService) Authenticate(ctx context.Context, clientID, clientSecret string) (string, int64, error) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" || clientSecret == "" {
		return "", 0, ErrInvalidCredentials
	}

	locked, err := s.bruteForce.IsLocked(ctx, clientID)
	if err != nil {
		return "", 0, err
	}
	if locked {
		return "", 0, ErrClientLocked
	}

	merchant, err := s.loadMerchant(ctx, clientID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			_ = s.bruteForce.RegisterFailure(ctx, clientID)
			return "", 0, ErrInvalidCredentials
		}
		return "", 0, err
	}
	if !merchant.IsActive() {
		_ = s.bruteForce.RegisterFailure(ctx, clientID)
		return "", 0, ErrInactiveMerchant
	}
	if !security.VerifySecret(merchant.ClientSecretHash, clientSecret) {
		_ = s.bruteForce.RegisterFailure(ctx, clientID)
		return "", 0, ErrInvalidCredentials
	}
	if err := s.bruteForce.Reset(ctx, clientID); err != nil {
		return "", 0, err
	}
	token, err := s.jwtManager.GenerateToken(*merchant, s.tokenTTL)
	if err != nil {
		return "", 0, err
	}
	return token, int64(s.tokenTTL.Seconds()), nil
}

func (s *AuthService) loadMerchant(ctx context.Context, clientID string) (*domain.Merchant, error) {
	notFound, err := s.merchantCache.IsClientNotFound(ctx, clientID)
	if err != nil {
		return nil, err
	}
	if notFound {
		return nil, repository.ErrNotFound
	}
	if merchant, found, err := s.merchantCache.GetByClientID(ctx, clientID); err != nil {
		return nil, err
	} else if found {
		return merchant, nil
	}

	merchant, err := s.merchantRepo.GetByClientID(ctx, clientID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			_ = s.merchantCache.SetClientNotFound(ctx, clientID)
		}
		return nil, err
	}
	if err := s.merchantCache.SetByClientID(ctx, *merchant); err != nil {
		return nil, err
	}
	return merchant, nil
}
