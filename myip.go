package myip

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// HTTPClient interface allows mocking HTTP requests in tests
type HTTPClient interface {
	Get(url string) (*http.Response, error)
}

// IPService represents a service that can determine external IP address
type IPService interface {
	GetIP() (net.IP, error)
}

// MyIP orchestrates multiple IP detection services for fault tolerance
type MyIP struct {
	services []IPService
}

// NewMyIP creates a MyIP instance with default services
func NewMyIP() *MyIP {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	return &MyIP{
		services: []IPService{
			NewCloudflareTraceService(client),
			NewPlainTextIPService(client, "https://api.ipify.org", "ipify"),
			NewPlainTextIPService(client, "https://icanhazip.com", "icanhazip"),
			NewPlainTextIPService(client, "https://ifconfig.me/ip", "ifconfig.me"),
			NewPlainTextIPService(client, "https://ipecho.net/plain", "ipecho"),
		},
	}
}

// NewMyIPWithServices creates a MyIP instance with custom services (useful for testing)
func NewMyIPWithServices(services []IPService) *MyIP {
	return &MyIP{
		services: services,
	}
}

// Get tries multiple IP services until one succeeds
func (m *MyIP) Get() (net.IP, error) {
	var lastErr error

	for _, service := range m.services {
		ip, err := service.GetIP()
		if err == nil && ip != nil {
			return ip, nil
		}
		lastErr = err
	}

	if lastErr != nil {
		return nil, fmt.Errorf("all IP services failed, last error: %w", lastErr)
	}
	return nil, fmt.Errorf("all IP services failed")
}

// CloudflareTraceService queries Cloudflare's CDN trace endpoint
type CloudflareTraceService struct {
	client HTTPClient
	url    string
}

func NewCloudflareTraceService(client HTTPClient) *CloudflareTraceService {
	return &CloudflareTraceService{
		client: client,
		url:    "https://www.cloudflare.com/cdn-cgi/trace",
	}
}

func (s *CloudflareTraceService) GetIP() (net.IP, error) {
	resp, err := s.client.Get(s.url)
	if err != nil {
		return nil, fmt.Errorf("cloudflare trace request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cloudflare trace returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read cloudflare response: %w", err)
	}

	return parseCloudflareTrace(string(body))
}

// parseCloudflareTrace extracts IP from Cloudflare's trace format (key=value pairs)
func parseCloudflareTrace(body string) (net.IP, error) {
	/*
	  ~$ curl https://www.cloudflare.com/cdn-cgi/trace
	  fl=1050f72
	  h=www.cloudflare.com
	  ip=242.3.45.74
	  ts=1765732492.514
	  visit_scheme=https
	  uag=curl/7.81.0
	  colo=EWR
	  sliver=none
	  http=http/2
	  loc=CA
	  tls=TLSv1.3
	  sni=plaintext
	  warp=off
	  gateway=off
	  rbi=off
	  kex=X25519
	*/
	lines := strings.Split(body, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "ip=") {
			ipStr := strings.TrimPrefix(line, "ip=")
			ip := net.ParseIP(ipStr)
			if ip == nil {
				return nil, fmt.Errorf("invalid IP in cloudflare trace: %s", ipStr)
			}
			return ip, nil
		}
	}
	return nil, fmt.Errorf("no IP found in cloudflare trace")
}

// PlainTextIPService queries services that return IP as plain text
// works for ipify.org, icanhazip.com, ifconfig.me, ipecho.net, etc.
type PlainTextIPService struct {
	client HTTPClient
	url    string
	name   string
}

func NewPlainTextIPService(client HTTPClient, url, name string) *PlainTextIPService {
	return &PlainTextIPService{
		client: client,
		url:    url,
		name:   name,
	}
}

func (s *PlainTextIPService) GetIP() (net.IP, error) {
	resp, err := s.client.Get(s.url)
	if err != nil {
		return nil, fmt.Errorf("%s request failed: %w", s.name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned status %d", s.name, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s response: %w", s.name, err)
	}

	return parsePlainTextIP(string(body), s.name)
}

// parsePlainTextIP extracts IP from plain text response
// handles whitespace, newlines, and optional extra text
func parsePlainTextIP(body, serviceName string) (net.IP, error) {
	// trim whitespace first
	body = strings.TrimSpace(body)

	// try to parse directly first, most plain text services simply
	// return the IP, or the IP and a newline.
	if ip := net.ParseIP(body); ip != nil {
		return ip, nil
	}

	// if that fails, maybe there is extra garbage, so try to extract IP
	re := regexp.MustCompile(`\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}`)
	match := re.FindString(body)
	if match == "" {
		return nil, fmt.Errorf("no IP found in %s response: %s", serviceName, body)
	}

	ip := net.ParseIP(match)
	if ip == nil {
		return nil, fmt.Errorf("invalid IP from %s: %s", serviceName, match)
	}
	return ip, nil
}
