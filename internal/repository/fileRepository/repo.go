package fileRepository

import (
	"bufio"
	"context"
	"dns-service/internal/domain"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
)

type FileRepo struct {
	path string
	mu   sync.RWMutex
}

func NewFileRepo(path string) *FileRepo {
	return &FileRepo{
		path: path,
	}
}

var (
	ErrNotFound     = errors.New("not found")
	ErrAlreadyExist = errors.New("already exist")
)

func (f *FileRepo) Store(ctx context.Context, server *domain.DnsServer) error {
	if server == nil {
		return errors.New("storing server into file repo: server can not be nil")
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	exists, err := f.exists(server.IP())
	if err != nil {
		return fmt.Errorf("storing server into file repo: %w", err)
	}

	if exists {
		return fmt.Errorf("storing server into file repo: %w", ErrAlreadyExist)
	}

	file, err := os.OpenFile(f.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("storing server into file repo: %w", err)
	}
	defer file.Close()

	if _, err := file.WriteString(fmt.Sprintf("nameserver %s\n", server.IP())); err != nil {
		return fmt.Errorf("storing server into file repo: %w", err)
	}

	return nil
}

func (f *FileRepo) Get(ctx context.Context, ip string) (*domain.DnsServer, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	f.mu.RLock()
	defer f.mu.RUnlock()

	file, err := os.Open(f.path)
	if err != nil {
		return nil, fmt.Errorf("getting server from file repo: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		currIP, ok := parseNameserverLine(scanner.Text())
		if !ok {
			continue
		}

		if currIP == ip {
			server, err := domain.RestoreServer(currIP)
			if err != nil {
				return nil, fmt.Errorf("getting server from file repo: %w", err)
			}

			return server, nil
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("getting server from file repo: %w", err)
	}

	return nil, fmt.Errorf("getting server from file repo: %w", ErrNotFound)
}

func (f *FileRepo) GetAll(ctx context.Context) ([]*domain.DnsServer, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	f.mu.RLock()
	defer f.mu.RUnlock()

	file, err := os.Open(f.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []*domain.DnsServer{}, nil
		}

		return nil, fmt.Errorf("getting all servers from file repo: %w", err)
	}
	defer file.Close()

	var servers []*domain.DnsServer

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		ip, ok := parseNameserverLine(scanner.Text())
		if !ok {
			continue
		}

		server, err := domain.RestoreServer(ip)
		if err != nil {
			return nil, fmt.Errorf("getting all servers from file repo: %w", err)
		}

		servers = append(servers, server)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("getting all servers from file repo: %w", err)
	}

	return servers, nil
}

func (f *FileRepo) Delete(ctx context.Context, ip string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	data, err := os.ReadFile(f.path)
	if err != nil {
		return fmt.Errorf("deleting server from file repo: %w", err)
	}

	lines := strings.Split(string(data), "\n")

	var result []string
	deleted := false

	for _, line := range lines {
		currIP, ok := parseNameserverLine(line)

		if ok && currIP == ip {
			deleted = true
			continue
		}

		if strings.TrimSpace(line) != "" {
			result = append(result, line)
		}
	}

	if !deleted {
		return fmt.Errorf("deleting server from file repo: %w", ErrNotFound)
	}

	content := strings.Join(result, "\n")
	if content != "" {
		content += "\n"
	}

	if err := os.WriteFile(f.path, []byte(content), 0644); err != nil {
		return fmt.Errorf("deleting server from file repo: %w", err)
	}

	return nil
}

func (f *FileRepo) exists(ip string) (bool, error) {
	file, err := os.Open(f.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}

		return false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		currIP, ok := parseNameserverLine(scanner.Text())
		if !ok {
			continue
		}

		if currIP == ip {
			return true, nil
		}
	}

	if err := scanner.Err(); err != nil {
		return false, err
	}

	return false, nil
}

func parseNameserverLine(line string) (string, bool) {
	fields := strings.Fields(line)

	if len(fields) != 2 {
		return "", false
	}

	if fields[0] != "nameserver" {
		return "", false
	}

	return fields[1], true
}
