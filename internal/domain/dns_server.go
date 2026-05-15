package domain

import (
	"errors"
	"net/netip"
)

var ErrInvalidIP = errors.New("invalid ip")

type DnsServer struct {
	ip string
}

func NewDnsServer(ip string) (*DnsServer, error) {
	parsedIP, err := parseIP(ip)
	if err != nil {
		return nil, err
	}

	return &DnsServer{
		ip: parsedIP.String(),
	}, nil
}

func RestoreServer(ip string) (*DnsServer, error) {
	parsedIP, err := parseIP(ip)
	if err != nil {
		return nil, err
	}

	return &DnsServer{
		ip: parsedIP.String(),
	}, nil
}

func (d *DnsServer) IP() string {
	return d.ip
}

func parseIP(ip string) (netip.Addr, error) {
	parsedIP, err := netip.ParseAddr(ip)
	if err != nil {
		return netip.Addr{}, ErrInvalidIP
	}

	return parsedIP, nil
}
