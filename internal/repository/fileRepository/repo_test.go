package fileRepository

import (
	"context"
	"dns-service/internal/domain"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newTestRepo(t *testing.T, content string) (*FileRepo, string) {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "resolv.conf")

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write test resolv.conf: %v", err)
	}

	return NewFileRepo(path), path
}

func TestFileRepo_Store_AddsDNSServer(t *testing.T) {
	repo, path := newTestRepo(t, "")

	server, err := domain.NewDnsServer("1.1.1.1")
	if err != nil {
		t.Fatalf("create dns server: %v", err)
	}

	err = repo.Store(context.Background(), server)
	if err != nil {
		t.Fatalf("store dns server: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read resolv.conf: %v", err)
	}

	want := "nameserver 1.1.1.1\n"
	if string(data) != want {
		t.Fatalf("unexpected file content\nwant: %q\ngot:  %q", want, string(data))
	}
}

func TestFileRepo_Store_ReturnsAlreadyExist(t *testing.T) {
	repo, _ := newTestRepo(t, "nameserver 1.1.1.1\n")

	server, err := domain.NewDnsServer("1.1.1.1")
	if err != nil {
		t.Fatalf("create dns server: %v", err)
	}

	err = repo.Store(context.Background(), server)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrAlreadyExist) {
		t.Fatalf("expected ErrAlreadyExist, got: %v", err)
	}
}

func TestFileRepo_Get_ReturnsDNSServer(t *testing.T) {
	repo, _ := newTestRepo(t, "nameserver 1.1.1.1\nnameserver 8.8.8.8\n")

	server, err := repo.Get(context.Background(), "8.8.8.8")
	if err != nil {
		t.Fatalf("get dns server: %v", err)
	}

	if server.IP() != "8.8.8.8" {
		t.Fatalf("unexpected ip: %s", server.IP())
	}
}

func TestFileRepo_Get_ReturnsNotFound(t *testing.T) {
	repo, _ := newTestRepo(t, "nameserver 1.1.1.1\n")

	_, err := repo.Get(context.Background(), "8.8.8.8")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}

func TestFileRepo_GetAll_ReturnsAllDNSServers(t *testing.T) {
	repo, _ := newTestRepo(t, `
# comment
nameserver 1.1.1.1
search local
nameserver 8.8.8.8
`)

	servers, err := repo.GetAll(context.Background())
	if err != nil {
		t.Fatalf("get all dns servers: %v", err)
	}

	if len(servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(servers))
	}

	if servers[0].IP() != "1.1.1.1" {
		t.Fatalf("unexpected first ip: %s", servers[0].IP())
	}

	if servers[1].IP() != "8.8.8.8" {
		t.Fatalf("unexpected second ip: %s", servers[1].IP())
	}
}

func TestFileRepo_Delete_RemovesDNSServer(t *testing.T) {
	repo, path := newTestRepo(t, "nameserver 1.1.1.1\nnameserver 8.8.8.8\n")

	err := repo.Delete(context.Background(), "1.1.1.1")
	if err != nil {
		t.Fatalf("delete dns server: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read resolv.conf: %v", err)
	}

	want := "nameserver 8.8.8.8\n"
	if string(data) != want {
		t.Fatalf("unexpected file content\nwant: %q\ngot:  %q", want, string(data))
	}
}

func TestFileRepo_Delete_ReturnsNotFound(t *testing.T) {
	repo, _ := newTestRepo(t, "nameserver 1.1.1.1\n")

	err := repo.Delete(context.Background(), "8.8.8.8")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}
