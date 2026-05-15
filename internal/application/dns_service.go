package application

import (
	"context"
	"dns-service/internal/domain"
	"dns-service/internal/repository/fileRepository"
	"errors"
	"fmt"
)

var (
	ErrAlreadyExist = errors.New("already exist")
	ErrNotFound     = errors.New("not found")
)

type Repository interface {
	Store(ctx context.Context, dns *domain.DnsServer) error
	Get(ctx context.Context, ip string) (*domain.DnsServer, error)
	GetAll(ctx context.Context) ([]*domain.DnsServer, error)
	Delete(ctx context.Context, ip string) error
}

type DnsService struct {
	repo Repository
}

func NewDnsService(repo Repository) (*DnsService, error) {
	if repo == nil {
		return nil, errors.New("create dns service: repository is not initialized")
	}

	return &DnsService{repo: repo}, nil
}

func (d *DnsService) CreateDnsServer(ctx context.Context, ip string) (*domain.DnsServer, error) {
	server, err := domain.NewDnsServer(ip)
	if err != nil {
		return nil, fmt.Errorf("create dns server with ip %s: %w", ip, err)
	}

	if err := d.repo.Store(ctx, server); err != nil {
		return nil, fmt.Errorf("create dns server with ip %s: %w", ip, mapRepositoryError(err))
	}

	return server, nil
}

func (d *DnsService) DeleteDnsServer(ctx context.Context, ip string) error {
	if err := d.repo.Delete(ctx, ip); err != nil {
		return fmt.Errorf("delete dns server with ip %s: %w", ip, mapRepositoryError(err))
	}

	return nil
}

func (d *DnsService) GetDnsServer(ctx context.Context, ip string) (*domain.DnsServer, error) {
	server, err := d.repo.Get(ctx, ip)
	if err != nil {
		return nil, fmt.Errorf("get dns server with ip %s: %w", ip, mapRepositoryError(err))
	}

	return server, nil
}

func (d *DnsService) GetAllDnsServers(ctx context.Context) ([]*domain.DnsServer, error) {
	servers, err := d.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all dns servers: %w", mapRepositoryError(err))
	}

	return servers, nil
}

func mapRepositoryError(err error) error {
	switch {
	case errors.Is(err, fileRepository.ErrAlreadyExist):
		return ErrAlreadyExist
	case errors.Is(err, fileRepository.ErrNotFound):
		return ErrNotFound
	default:
		return err
	}
}
