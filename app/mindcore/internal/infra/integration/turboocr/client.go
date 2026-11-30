package turboocr

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration/turboocr/internalpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const maxMessageBytes = 256 << 20

// Public aliases keep the upstream wire contract available to runtime
// adapters without leaking the generated package into their API surface.
type OCRRequest = internalpb.OCRRequest
type OCRResponse = internalpb.OCRResponse
type OCRBatchRequest = internalpb.OCRBatchRequest
type OCRBatchResponse = internalpb.OCRBatchResponse
type OCRPDFRequest = internalpb.OCRPDFRequest
type OCRPDFResponse = internalpb.OCRPDFResponse
type OCRPageResult = internalpb.OCRPageResult
type OCRResult = internalpb.OCRResult
type BoundingBox = internalpb.BoundingBox
type HealthResponse = internalpb.HealthResponse

type Endpoint struct {
	Target     string
	ServerName string
	TLS        bool
}

type RPCError struct {
	Code       string
	StatusCode codes.Code
	Message    string
}

func (e *RPCError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("TurboOCR gRPC %s: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("TurboOCR gRPC %s (%s): %s", e.StatusCode, e.Code, e.Message)
}

func ErrorCode(err error) string {
	var rpcErr *RPCError
	if errors.As(err, &rpcErr) {
		return rpcErr.Code
	}
	return ""
}

func GRPCStatusCode(err error) codes.Code {
	var rpcErr *RPCError
	if errors.As(err, &rpcErr) {
		return rpcErr.StatusCode
	}
	return status.Code(err)
}

func ParseEndpoint(value string) (Endpoint, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return Endpoint{}, fmt.Errorf("endpoint is required")
	}

	tlsEnabled := false
	authority := raw
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil {
			return Endpoint{}, fmt.Errorf("invalid gRPC endpoint: %w", err)
		}
		switch strings.ToLower(parsed.Scheme) {
		case "grpc":
		case "grpcs":
			tlsEnabled = true
		default:
			return Endpoint{}, fmt.Errorf("endpoint scheme must be grpc or grpcs")
		}
		if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Path != "" && parsed.Path != "/") {
			return Endpoint{}, fmt.Errorf("gRPC endpoint must not contain credentials, path, query, or fragment")
		}
		authority = parsed.Host
	}

	host, portText, err := net.SplitHostPort(authority)
	if err != nil || strings.TrimSpace(host) == "" {
		return Endpoint{}, fmt.Errorf("gRPC endpoint must use host:port format")
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return Endpoint{}, fmt.Errorf("gRPC endpoint has an invalid port")
	}
	return Endpoint{
		Target:     net.JoinHostPort(host, strconv.Itoa(port)),
		ServerName: host,
		TLS:        tlsEnabled,
	}, nil
}

type Client struct {
	connection *grpc.ClientConn
	service    internalpb.OCRServiceClient
}

func NewClient(endpoint string) (*Client, error) {
	parsed, err := ParseEndpoint(endpoint)
	if err != nil {
		return nil, err
	}
	transport := credentials.TransportCredentials(insecure.NewCredentials())
	if parsed.TLS {
		transport = credentials.NewTLS(&tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: parsed.ServerName,
		})
	}
	connection, err := grpc.NewClient(
		parsed.Target,
		grpc.WithTransportCredentials(transport),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallSendMsgSize(maxMessageBytes),
			grpc.MaxCallRecvMsgSize(maxMessageBytes),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create TurboOCR gRPC client: %w", err)
	}
	return &Client{connection: connection, service: internalpb.NewOCRServiceClient(connection)}, nil
}

func (c *Client) Close() error {
	if c == nil || c.connection == nil {
		return nil
	}
	return c.connection.Close()
}

func (c *Client) Health(ctx context.Context) (*internalpb.HealthResponse, error) {
	var trailer metadata.MD
	response, err := c.service.Health(ctx, &internalpb.HealthRequest{}, grpc.Trailer(&trailer))
	return response, wrapRPCError(err, trailer)
}

func (c *Client) Recognize(ctx context.Context, request *internalpb.OCRRequest) (*internalpb.OCRResponse, error) {
	var trailer metadata.MD
	response, err := c.service.Recognize(ctx, request, grpc.Trailer(&trailer))
	return response, wrapRPCError(err, trailer)
}

func (c *Client) RecognizeBatch(ctx context.Context, request *internalpb.OCRBatchRequest) (*internalpb.OCRBatchResponse, error) {
	var trailer metadata.MD
	response, err := c.service.RecognizeBatch(ctx, request, grpc.Trailer(&trailer))
	return response, wrapRPCError(err, trailer)
}

func (c *Client) RecognizePDF(ctx context.Context, request *internalpb.OCRPDFRequest) (*internalpb.OCRPDFResponse, error) {
	var trailer metadata.MD
	response, err := c.service.RecognizePDF(ctx, request, grpc.Trailer(&trailer))
	return response, wrapRPCError(err, trailer)
}

func wrapRPCError(err error, trailer metadata.MD) error {
	if err == nil {
		return nil
	}
	grpcStatus, ok := status.FromError(err)
	if !ok {
		return err
	}
	return &RPCError{
		Code:       strings.TrimSpace(firstMetadataValue(trailer, "x-error-code")),
		StatusCode: grpcStatus.Code(),
		Message:    strings.TrimSpace(grpcStatus.Message()),
	}
}

func firstMetadataValue(values metadata.MD, key string) string {
	items := values.Get(key)
	if len(items) == 0 {
		return ""
	}
	return items[0]
}
