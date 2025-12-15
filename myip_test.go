package myip

import (
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockHTTPClient is a mock implementation of HTTPClient
type MockHTTPClient struct {
	mock.Mock
}

func (m *MockHTTPClient) Get(url string) (*http.Response, error) {
	args := m.Called(url)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*http.Response), args.Error(1)
}

// mockResponse creates a mock HTTP response with the given body and status
func mockResponse(body string, statusCode int) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// TestCloudflareTraceService tests the Cloudflare CDN trace service
func TestCloudflareTraceService(t *testing.T) {
	traceResponse := `fl=11f562
h=www.cloudflare.com
ip=242.3.45.74
ts=1765713031.296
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
kex=X25519`

	mockClient := new(MockHTTPClient)
	mockClient.On("Get", "https://www.cloudflare.com/cdn-cgi/trace").
		Return(mockResponse(traceResponse, http.StatusOK), nil)

	service := NewCloudflareTraceService(mockClient)
	ip, err := service.GetIP()

	assert.NoError(t, err)
	assert.NotNil(t, ip)
	assert.Equal(t, "242.3.45.74", ip.String())
	mockClient.AssertExpectations(t)
}

func TestCloudflareTraceService_HTTPError(t *testing.T) {
	mockClient := new(MockHTTPClient)
	mockClient.On("Get", "https://www.cloudflare.com/cdn-cgi/trace").
		Return(nil, errors.New("network error"))

	service := NewCloudflareTraceService(mockClient)
	ip, err := service.GetIP()

	assert.Error(t, err)
	assert.Nil(t, ip)
	assert.Contains(t, err.Error(), "cloudflare trace request failed")
	mockClient.AssertExpectations(t)
}

func TestCloudflareTraceService_BadStatus(t *testing.T) {
	mockClient := new(MockHTTPClient)
	mockClient.On("Get", "https://www.cloudflare.com/cdn-cgi/trace").
		Return(mockResponse("error", http.StatusInternalServerError), nil)

	service := NewCloudflareTraceService(mockClient)
	ip, err := service.GetIP()

	assert.Error(t, err)
	assert.Nil(t, ip)
	assert.Contains(t, err.Error(), "returned status 500")
	mockClient.AssertExpectations(t)
}

func TestCloudflareTraceService_InvalidIP(t *testing.T) {
	mockClient := new(MockHTTPClient)
	mockClient.On("Get", "https://www.cloudflare.com/cdn-cgi/trace").
		Return(mockResponse("ip=invalid", http.StatusOK), nil)

	service := NewCloudflareTraceService(mockClient)
	ip, err := service.GetIP()

	assert.Error(t, err)
	assert.Nil(t, ip)
	assert.Contains(t, err.Error(), "invalid IP in cloudflare trace")
	mockClient.AssertExpectations(t)
}

func TestCloudflareTraceService_MissingIP(t *testing.T) {
	mockClient := new(MockHTTPClient)
	mockClient.On("Get", "https://www.cloudflare.com/cdn-cgi/trace").
		Return(mockResponse("fl=11f562\nh=www.cloudflare.com", http.StatusOK), nil)

	service := NewCloudflareTraceService(mockClient)
	ip, err := service.GetIP()

	assert.Error(t, err)
	assert.Nil(t, ip)
	assert.Contains(t, err.Error(), "no IP found in cloudflare trace")
	mockClient.AssertExpectations(t)
}

// TestPlainTextIPService tests the plain text IP service
func TestPlainTextIPService(t *testing.T) {
	mockClient := new(MockHTTPClient)
	testURL := "https://test.example.com"
	mockClient.On("Get", testURL).
		Return(mockResponse("98.207.254.136", http.StatusOK), nil)

	service := NewPlainTextIPService(mockClient, testURL, "test-service")
	ip, err := service.GetIP()

	assert.NoError(t, err)
	assert.NotNil(t, ip)
	assert.Equal(t, "98.207.254.136", ip.String())
	mockClient.AssertExpectations(t)
}

func TestPlainTextIPService_WithWhitespace(t *testing.T) {
	mockClient := new(MockHTTPClient)
	testURL := "https://test.example.com"
	mockClient.On("Get", testURL).
		Return(mockResponse("  98.207.254.136\n", http.StatusOK), nil)

	service := NewPlainTextIPService(mockClient, testURL, "test-service")
	ip, err := service.GetIP()

	assert.NoError(t, err)
	assert.NotNil(t, ip)
	assert.Equal(t, "98.207.254.136", ip.String())
	mockClient.AssertExpectations(t)
}

func TestPlainTextIPService_WithExtraText(t *testing.T) {
	mockClient := new(MockHTTPClient)
	testURL := "https://test.example.com"
	mockClient.On("Get", testURL).
		Return(mockResponse("Your IP: 192.0.2.100\n", http.StatusOK), nil)

	service := NewPlainTextIPService(mockClient, testURL, "test-service")
	ip, err := service.GetIP()

	assert.NoError(t, err)
	assert.NotNil(t, ip)
	assert.Equal(t, "192.0.2.100", ip.String())
	mockClient.AssertExpectations(t)
}

func TestPlainTextIPService_HTTPError(t *testing.T) {
	mockClient := new(MockHTTPClient)
	testURL := "https://test.example.com"
	mockClient.On("Get", testURL).
		Return(nil, errors.New("network error"))

	service := NewPlainTextIPService(mockClient, testURL, "test-service")
	ip, err := service.GetIP()

	assert.Error(t, err)
	assert.Nil(t, ip)
	assert.Contains(t, err.Error(), "test-service request failed")
	mockClient.AssertExpectations(t)
}

func TestPlainTextIPService_BadStatus(t *testing.T) {
	mockClient := new(MockHTTPClient)
	testURL := "https://test.example.com"
	mockClient.On("Get", testURL).
		Return(mockResponse("error", http.StatusNotFound), nil)

	service := NewPlainTextIPService(mockClient, testURL, "test-service")
	ip, err := service.GetIP()

	assert.Error(t, err)
	assert.Nil(t, ip)
	assert.Contains(t, err.Error(), "test-service returned status 404")
	mockClient.AssertExpectations(t)
}

func TestPlainTextIPService_InvalidIP(t *testing.T) {
	mockClient := new(MockHTTPClient)
	testURL := "https://test.example.com"
	mockClient.On("Get", testURL).
		Return(mockResponse("not-an-ip", http.StatusOK), nil)

	service := NewPlainTextIPService(mockClient, testURL, "test-service")
	ip, err := service.GetIP()

	assert.Error(t, err)
	assert.Nil(t, ip)
	assert.Contains(t, err.Error(), "no IP found in test-service response")
	mockClient.AssertExpectations(t)
}

// TestMyIP_SuccessFirstService tests that Get returns from the first working service
func TestMyIP_SuccessFirstService(t *testing.T) {
	mockService := new(MockIPService)
	mockService.On("GetIP").Return(net.ParseIP("1.2.3.4"), nil)

	myip := NewMyIPWithServices([]IPService{mockService})
	ip, err := myip.Get()

	assert.NoError(t, err)
	assert.NotNil(t, ip)
	assert.Equal(t, "1.2.3.4", ip.String())
	mockService.AssertExpectations(t)
}

// TestMyIP_FaultTolerance tests that Get tries multiple services if first fails
func TestMyIP_FaultTolerance(t *testing.T) {
	failingService := new(MockIPService)
	failingService.On("GetIP").Return(nil, errors.New("service unavailable"))

	successService := new(MockIPService)
	successService.On("GetIP").Return(net.ParseIP("5.6.7.8"), nil)

	myip := NewMyIPWithServices([]IPService{failingService, successService})
	ip, err := myip.Get()

	assert.NoError(t, err)
	assert.NotNil(t, ip)
	assert.Equal(t, "5.6.7.8", ip.String())
	failingService.AssertExpectations(t)
	successService.AssertExpectations(t)
}

// TestMyIP_AllServicesFail tests that Get returns error when all services fail
func TestMyIP_AllServicesFail(t *testing.T) {
	service1 := new(MockIPService)
	service1.On("GetIP").Return(nil, errors.New("error 1"))

	service2 := new(MockIPService)
	service2.On("GetIP").Return(nil, errors.New("error 2"))

	myip := NewMyIPWithServices([]IPService{service1, service2})
	ip, err := myip.Get()

	assert.Error(t, err)
	assert.Nil(t, ip)
	assert.Contains(t, err.Error(), "all IP services failed")
	assert.Contains(t, err.Error(), "error 2")
	service1.AssertExpectations(t)
	service2.AssertExpectations(t)
}

// TestMyIP_NilIPReturnedAsFailure tests that nil IP is treated as a failure
func TestMyIP_NilIPReturnedAsFailure(t *testing.T) {
	serviceReturningNil := new(MockIPService)
	serviceReturningNil.On("GetIP").Return(nil, nil)

	successService := new(MockIPService)
	successService.On("GetIP").Return(net.ParseIP("10.0.0.1"), nil)

	myip := NewMyIPWithServices([]IPService{serviceReturningNil, successService})
	ip, err := myip.Get()

	assert.NoError(t, err)
	assert.NotNil(t, ip)
	assert.Equal(t, "10.0.0.1", ip.String())
	serviceReturningNil.AssertExpectations(t)
	successService.AssertExpectations(t)
}

// TestParseCloudflareTrace tests the parsing function directly
func TestParseCloudflareTrace(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expectIP  string
		expectErr bool
	}{
		{
			name: "valid trace",
			input: `fl=11f562
h=www.cloudflare.com
ip=242.3.45.74
ts=1765713031.296`,
			expectIP:  "242.3.45.74",
			expectErr: false,
		},
		{
			name:      "missing ip field",
			input:     "fl=11f562\nh=www.cloudflare.com",
			expectIP:  "",
			expectErr: true,
		},
		{
			name:      "invalid ip",
			input:     "ip=not.an.ip.address",
			expectIP:  "",
			expectErr: true,
		},
		{
			name:      "empty response",
			input:     "",
			expectIP:  "",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, err := parseCloudflareTrace(tt.input)
			if tt.expectErr {
				assert.Error(t, err)
				assert.Nil(t, ip)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, ip)
				assert.Equal(t, tt.expectIP, ip.String())
			}
		})
	}
}

// TestParsePlainTextIP tests the plain text parsing function directly
func TestParsePlainTextIP(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expectIP  string
		expectErr bool
	}{
		{
			name:      "plain ip",
			input:     "1.2.3.4",
			expectIP:  "1.2.3.4",
			expectErr: false,
		},
		{
			name:      "ip with newline",
			input:     "1.2.3.4\n",
			expectIP:  "1.2.3.4",
			expectErr: false,
		},
		{
			name:      "ip with whitespace",
			input:     "  1.2.3.4  \n",
			expectIP:  "1.2.3.4",
			expectErr: false,
		},
		{
			name:      "ip with extra text",
			input:     "Your IP: 192.0.2.100",
			expectIP:  "192.0.2.100",
			expectErr: false,
		},
		{
			name:      "invalid ip",
			input:     "not.an.ip",
			expectIP:  "",
			expectErr: true,
		},
		{
			name:      "empty response",
			input:     "",
			expectIP:  "",
			expectErr: true,
		},
		{
			name:      "no ip in text",
			input:     "error occurred",
			expectIP:  "",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip, err := parsePlainTextIP(tt.input, "test")
			if tt.expectErr {
				assert.Error(t, err)
				assert.Nil(t, ip)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, ip)
				assert.Equal(t, tt.expectIP, ip.String())
			}
		})
	}
}

// MockIPService is a mock implementation of IPService for testing
type MockIPService struct {
	mock.Mock
}

func (m *MockIPService) GetIP() (net.IP, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(net.IP), args.Error(1)
}
