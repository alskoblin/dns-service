package cli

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

type DeleteResponse struct {
	IP string `json:"ip"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
