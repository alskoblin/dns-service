package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"dns-service/internal/application"
	"dns-service/internal/domain"
)

type DnsService interface {
	CreateDnsServer(ctx context.Context, ip string) (*domain.DnsServer, error)
	GetDnsServer(ctx context.Context, ip string) (*domain.DnsServer, error)
	GetAllDnsServers(ctx context.Context) ([]*domain.DnsServer, error)
	DeleteDnsServer(ctx context.Context, ip string) error
}

type CreateRequest struct {
	IP string `json:"ip"`
}

type CreateResponse struct {
	IP string `json:"ip"`
}

type GetResponse struct {
	IP string `json:"ip"`
}

type GetAllResponse struct {
	Servers []DnsServerResponse `json:"servers"`
}

type DnsServerResponse struct {
	IP string `json:"ip"`
}

type DeleteRequest struct {
	IP string `json:"ip"`
}

type DeleteResponse struct {
	IP string `json:"ip"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type ServerHandler struct {
	service DnsService
}

func NewServerHandler(service DnsService) (*ServerHandler, error) {
	if service == nil {
		return nil, errors.New("creating server handler : dns service is not initialized")
	}
	return &ServerHandler{
		service: service,
	}, nil
}

func (s *ServerHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid json body",
		})
		return
	}

	server, err := s.service.CreateDnsServer(r.Context(), req.IP)
	if err != nil {
		log.Printf("handling create dns request: %v", err)
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, CreateResponse{
		IP: server.IP(),
	})
}

func (s *ServerHandler) Get(w http.ResponseWriter, r *http.Request) {
	ip := r.PathValue("ip")
	if ip == "" {
		ip = r.URL.Query().Get("ip")
	}

	if ip == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "ip is required",
		})
		return
	}

	server, err := s.service.GetDnsServer(r.Context(), ip)
	if err != nil {
		log.Printf("handling get dns request: %v", err)
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, GetResponse{
		IP: server.IP(),
	})
}

func (s *ServerHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	servers, err := s.service.GetAllDnsServers(r.Context())
	if err != nil {
		log.Printf("handling get all dns request: %v", err)
		writeServiceError(w, err)
		return
	}

	res := GetAllResponse{
		Servers: make([]DnsServerResponse, 0, len(servers)),
	}

	for _, server := range servers {
		res.Servers = append(res.Servers, DnsServerResponse{
			IP: server.IP(),
		})
	}

	writeJSON(w, http.StatusOK, res)
}

func (s *ServerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ip := r.PathValue("ip")
	if ip == "" {
		ip = r.URL.Query().Get("ip")
	}

	if ip == "" {
		var req DeleteRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{
				Error: "ip is required",
			})
			return
		}

		ip = req.IP
	}

	if ip == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "ip is required",
		})
		return
	}

	if err := s.service.DeleteDnsServer(r.Context(), ip); err != nil {
		log.Printf("handling delete dns request: %v", err)
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, DeleteResponse{
		IP: ip,
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrAlreadyExist):
		writeJSON(w, http.StatusConflict, ErrorResponse{
			Error: "dns server already exists",
		})
	case errors.Is(err, application.ErrNotFound):
		writeJSON(w, http.StatusNotFound, ErrorResponse{
			Error: "dns server not found",
		})
	case errors.Is(err, domain.ErrInvalidIP):
		writeJSON(w, http.StatusBadRequest, ErrorResponse{
			Error: "invalid ip",
		})
	default:
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{
			Error: "internal server error",
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("writing json response: %v", err)
	}
}
