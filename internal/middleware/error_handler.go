package middleware

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrorInterceptor returns a unary server interceptor that handles errors consistently
func ErrorInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		resp, err := handler(ctx, req)
		
		if err != nil {
			// Extract request ID and company ID for logging
			requestID := getRequestIDFromContext(ctx)
			companyID := extractCompanyID(req)
			
			// Convert error to appropriate gRPC status
			grpcStatus := convertToGRPCStatus(err)
			
			// Log the error with context
			logger.Error("Request error",
				"method", info.FullMethod,
				"request_id", requestID,
				"company_id", companyID,
				"error", err.Error(),
				"grpc_code", grpcStatus.Code().String(),
			)
			
			return resp, grpcStatus.Err()
		}
		
		return resp, nil
	}
}

// convertToGRPCStatus converts internal errors to appropriate gRPC status codes
func convertToGRPCStatus(err error) *status.Status {
	if err == nil {
		return status.New(codes.OK, "")
	}
	
	// Handle database errors
	if errors.Is(err, sql.ErrNoRows) {
		return status.New(codes.NotFound, "resource not found")
	}
	
	// Handle validation errors (could be extended with custom error types)
	if validationErr, ok := err.(*ValidationError); ok {
		return status.New(codes.InvalidArgument, validationErr.Message)
	}
	
	// Handle context errors
	if errors.Is(err, context.Canceled) {
		return status.New(codes.Canceled, "request cancelled")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return status.New(codes.DeadlineExceeded, "request deadline exceeded")
	}
	
	// Default to internal error
	return status.New(codes.Internal, "internal server error")
}

// getRequestIDFromContext extracts request ID from context
func getRequestIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value("request_id").(string); ok {
		return id
	}
	return ""
}

// ValidationError represents a validation error
type ValidationError struct {
	Message string
	Field   string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

