package middleware

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// LoggingInterceptor returns a unary server interceptor that logs requests and responses
func LoggingInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()
		
		// Generate or extract request ID
		requestID := getOrCreateRequestID(ctx)
		ctx = context.WithValue(ctx, "request_id", requestID)
		
		// Extract metadata
		md, _ := metadata.FromIncomingContext(ctx)
		peerInfo, _ := peer.FromContext(ctx)
		
		// Extract company_id from request if available
		companyID := extractCompanyID(req)
		
		// Log incoming request
		logger.Info("gRPC request received",
			"method", info.FullMethod,
			"request_id", requestID,
			"company_id", companyID,
			"peer", peerInfo.Addr.String(),
			"user_agent", getMetadataValue(md, "user-agent"),
		)
		
		// Call the handler
		resp, err := handler(ctx, req)
		
		// Calculate duration
		duration := time.Since(start)
		
		// Get status code
		st, _ := status.FromError(err)
		statusCode := st.Code().String()
		
		// Log response or error
		if err != nil {
			logger.Error("gRPC request failed",
				"method", info.FullMethod,
				"request_id", requestID,
				"company_id", companyID,
				"status", statusCode,
				"error", err.Error(),
				"duration_ms", duration.Milliseconds(),
			)
		} else {
			logger.Info("gRPC request completed",
				"method", info.FullMethod,
				"request_id", requestID,
				"company_id", companyID,
				"status", statusCode,
				"duration_ms", duration.Milliseconds(),
			)
		}
		
		return resp, err
	}
}

// getOrCreateRequestID extracts request ID from context or creates a new one
func getOrCreateRequestID(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if ok {
		requestIDs := md.Get("x-request-id")
		if len(requestIDs) > 0 && requestIDs[0] != "" {
			return requestIDs[0]
		}
	}
	
	// Check if request ID was already set in context
	if id, ok := ctx.Value("request_id").(string); ok && id != "" {
		return id
	}
	
	// Generate new request ID
	return uuid.New().String()
}

// extractCompanyID attempts to extract company_id from the request
func extractCompanyID(req interface{}) string {
	// Use type assertion to extract company_id from common request types
	type companyIDGetter interface {
		GetCompanyId() string
	}
	
	if getter, ok := req.(companyIDGetter); ok {
		return getter.GetCompanyId()
	}
	
	return ""
}

// getMetadataValue safely extracts a value from metadata
func getMetadataValue(md metadata.MD, key string) string {
	values := md.Get(key)
	if len(values) > 0 {
		return values[0]
	}
	return ""
}

