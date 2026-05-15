package application

import (
	"context"
	"errors"
	"testing"

	"dns-service/internal/domain"
)

type fakeRepo struct {
	servers map[string]*domain.DnsServer

	storeErr  error
	getErr    error
	getAllErr error
	deleteErr error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		servers: make(map[string]*domain.DnsServer),
	}
}

func (f *fakeRepo) Store(ctx context.Context, dns *domain.DnsServer) error {
	if f.storeErr != nil {
		return f.storeErr
	}

	if _, ok := f.servers[dns.IP()]; ok {
		return ErrAlreadyExist
	}

	f.servers[dns.IP()] = dns
	return nil
}

func (f *fakeRepo) Get(ctx context.Context, ip string) (*domain.DnsServer, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}

	server, ok := f.servers[ip]
	if !ok {
		return nil, ErrNotFound
	}

	return server, nil
}

func (f *fakeRepo) GetAll(ctx context.Context) ([]*domain.DnsServer, error) {
	if f.getAllErr != nil {
		return nil, f.getAllErr
	}

	servers := make([]*domain.DnsServer, 0, len(f.servers))
	for _, server := range f.servers {
		servers = append(servers, server)
	}

	return servers, nil
}

func (f *fakeRepo) Delete(ctx context.Context, ip string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}

	if _, ok := f.servers[ip]; !ok {
		return ErrNotFound
	}

	delete(f.servers, ip)
	return nil
}

func TestDnsService_CreateDnsServer_Success(t *testing.T) {
	repo := newFakeRepo()

	service, err := NewDnsService(repo)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	server, err := service.CreateDnsServer(context.Background(), "1.1.1.1")
	if err != nil {
		t.Fatalf("create dns server: %v", err)
	}

	if server.IP() != "1.1.1.1" {
		t.Fatalf("unexpected ip: %s", server.IP())
	}

	if _, ok := repo.servers["1.1.1.1"]; !ok {
		t.Fatal("server was not stored in repo")
	}
}

func TestDnsService_CreateDnsServer_InvalidIP(t *testing.T) {
	repo := newFakeRepo()

	service, err := NewDnsService(repo)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	_, err = service.CreateDnsServer(context.Background(), "999.999.999.999")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, domain.ErrInvalidIP) {
		t.Fatalf("expected ErrInvalidIP, got: %v", err)
	}
}

func TestDnsService_CreateDnsServer_AlreadyExist(t *testing.T) {
	repo := newFakeRepo()

	existing, err := domain.NewDnsServer("1.1.1.1")
	if err != nil {
		t.Fatalf("create existing server: %v", err)
	}

	repo.servers["1.1.1.1"] = existing

	service, err := NewDnsService(repo)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	_, err = service.CreateDnsServer(context.Background(), "1.1.1.1")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrAlreadyExist) {
		t.Fatalf("expected ErrAlreadyExist, got: %v", err)
	}
}

func TestDnsService_GetDnsServer_Success(t *testing.T) {
	repo := newFakeRepo()

	server, err := domain.NewDnsServer("8.8.8.8")
	if err != nil {
		t.Fatalf("create server: %v", err)
	}

	repo.servers["8.8.8.8"] = server

	service, err := NewDnsService(repo)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	got, err := service.GetDnsServer(context.Background(), "8.8.8.8")
	if err != nil {
		t.Fatalf("get dns server: %v", err)
	}

	if got.IP() != "8.8.8.8" {
		t.Fatalf("unexpected ip: %s", got.IP())
	}
}

func TestDnsService_GetDnsServer_NotFound(t *testing.T) {
	repo := newFakeRepo()

	service, err := NewDnsService(repo)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	_, err = service.GetDnsServer(context.Background(), "8.8.8.8")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}

func TestDnsService_GetAllDnsServers_Success(t *testing.T) {
	repo := newFakeRepo()

	server1, err := domain.NewDnsServer("1.1.1.1")
	if err != nil {
		t.Fatalf("create server1: %v", err)
	}

	server2, err := domain.NewDnsServer("8.8.8.8")
	if err != nil {
		t.Fatalf("create server2: %v", err)
	}

	repo.servers[server1.IP()] = server1
	repo.servers[server2.IP()] = server2

	service, err := NewDnsService(repo)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	servers, err := service.GetAllDnsServers(context.Background())
	if err != nil {
		t.Fatalf("get all dns servers: %v", err)
	}

	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}
}

func TestDnsService_DeleteDnsServer_Success(t *testing.T) {
	repo := newFakeRepo()

	server, err := domain.NewDnsServer("1.1.1.1")
	if err != nil {
		t.Fatalf("create server: %v", err)
	}

	repo.servers["1.1.1.1"] = server

	service, err := NewDnsService(repo)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	err = service.DeleteDnsServer(context.Background(), "1.1.1.1")
	if err != nil {
		t.Fatalf("delete dns server: %v", err)
	}

	if _, ok := repo.servers["1.1.1.1"]; ok {
		t.Fatal("server was not deleted from repo")
	}
}

func TestDnsService_DeleteDnsServer_NotFound(t *testing.T) {
	repo := newFakeRepo()

	service, err := NewDnsService(repo)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}

	err = service.DeleteDnsServer(context.Background(), "1.1.1.1")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}
