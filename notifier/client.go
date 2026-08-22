package notifier

import (
	"context"
	"fmt"
	"time"

	"github.com/minisource/go-common/grpcclient"
	"github.com/minisource/go-common/logging"
	"github.com/minisource/go-sdk/auth"
	pb "github.com/minisource/go-sdk/notifier/proto/notifier/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Client wraps the gRPC notification service client
type Client struct {
	grpcClient          *grpcclient.Client
	notificationService pb.NotificationServiceClient
	templateService     pb.TemplateServiceClient
	preferenceService   pb.PreferenceServiceClient
	authClient          *auth.Client
	logger              logging.Logger
}

// Config holds client configuration
type Config struct {
	Address     string        // gRPC server address (e.g., "localhost:9003")
	Timeout     time.Duration // Default timeout for requests
	AuthClient  *auth.Client  // Auth client for service authentication (optional)
	Logger      logging.Logger
	RetryConfig *grpcclient.RetryConfig
}

// NewClient creates a new notifier client
func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}

	if cfg.Logger == nil {
		cfg.Logger = logging.NewLogger(&logging.LoggerConfig{
			Level:  "info",
			Logger: "zap",
		})
	}

	retryConfig := grpcclient.DefaultRetryConfig()
	if cfg.RetryConfig != nil {
		retryConfig = *cfg.RetryConfig
	}

	var interceptors []grpc.UnaryClientInterceptor
	var streamInterceptors []grpc.StreamClientInterceptor

	// Add auth interceptor if auth client is provided
	if cfg.AuthClient != nil {
		interceptors = append(interceptors, authInterceptor(cfg.AuthClient, cfg.Logger))
		streamInterceptors = append(streamInterceptors, authStreamInterceptor(cfg.AuthClient, cfg.Logger))
	}

	grpcClient, err := grpcclient.NewClient(ctx, grpcclient.Config{
		Target:             cfg.Address,
		ServiceName:        "notifier-service",
		RetryConfig:        retryConfig,
		Logger:             cfg.Logger,
		Interceptors:       interceptors,
		StreamInterceptors: streamInterceptors,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC client: %w", err)
	}

	conn := grpcClient.Conn()

	return &Client{
		grpcClient:          grpcClient,
		notificationService: pb.NewNotificationServiceClient(conn),
		templateService:     pb.NewTemplateServiceClient(conn),
		preferenceService:   pb.NewPreferenceServiceClient(conn),
		authClient:          cfg.AuthClient,
		logger:              cfg.Logger,
	}, nil
}

// authInterceptor creates a gRPC unary interceptor that adds auth token to requests
func authInterceptor(authClient *auth.Client, logger logging.Logger) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		// Get token from auth client
		token, err := authClient.GetToken(ctx)
		if err != nil {
			logger.Error(logging.General, logging.ExternalService, "Failed to get auth token", map[logging.ExtraKey]interface{}{
				"error": err.Error(),
			})
			return fmt.Errorf("failed to get auth token: %w", err)
		}

		logger.Debug(logging.General, logging.ExternalService, "Adding auth token to request", map[logging.ExtraKey]interface{}{
			"method": method,
		})

		return grpcclient.BearerAuthInterceptor(token)(ctx, method, req, reply, cc, invoker, opts...)
	}
}

// authStreamInterceptor creates a gRPC stream interceptor that adds auth token to requests
func authStreamInterceptor(authClient *auth.Client, logger logging.Logger) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		// Get token from auth client
		token, err := authClient.GetToken(ctx)
		if err != nil {
			logger.Error(logging.General, logging.ExternalService, "Failed to get auth token for stream", map[logging.ExtraKey]interface{}{
				"error": err.Error(),
			})
			return nil, fmt.Errorf("failed to get auth token: %w", err)
		}

		logger.Debug(logging.General, logging.ExternalService, "Adding auth token to stream", map[logging.ExtraKey]interface{}{
			"method": method,
		})

		return grpcclient.BearerAuthStreamInterceptor(token)(ctx, desc, cc, method, streamer, opts...)
	}
}

// Close closes the client connection
func (c *Client) Close() error {
	c.logger.Info(logging.General, logging.ExternalService, "Closing notifier client", nil)
	return c.grpcClient.Close()
}

// CreateNotificationRequest is a convenience struct for creating notifications
type CreateNotificationRequest struct {
	UserID         string
	Type           pb.NotificationType
	Priority       pb.NotificationPriority
	RecipientEmail string
	RecipientPhone string
	RecipientID    string
	Subject        string
	Body           string
	Metadata       map[string]string
	TemplateID     string
	ScheduledAt    *time.Time

	// Tenant context — required for tenant-scoped notifications.
	// nil means global/system notification.
	//
	// TODO: proto (notifier.proto) does not yet have a tenant_id field.
	// Setting TenantID here will NOT propagate via gRPC until the proto
	// is updated and regenerated. For now, use the HTTP client path
	// (http_client.go) which fully propagates X-Tenant-Id.
	TenantID *string

	// ApplicationCode identifies the calling service.
	// TODO: same proto limitation as TenantID — not propagated via gRPC yet.
	ApplicationCode string
}

// CreateNotification creates a new notification
func (c *Client) CreateNotification(ctx context.Context, req *CreateNotificationRequest) (string, error) {
	grpcReq := &pb.CreateNotificationRequest{
		UserId:         req.UserID,
		Type:           req.Type,
		Priority:       req.Priority,
		RecipientEmail: req.RecipientEmail,
		RecipientPhone: req.RecipientPhone,
		RecipientId:    req.RecipientID,
		Subject:        req.Subject,
		Body:           req.Body,
		Metadata:       req.Metadata,
		TemplateId:     req.TemplateID,
	}

	if req.ScheduledAt != nil {
		grpcReq.ScheduledAt = timestamppb.New(*req.ScheduledAt)
	}

	resp, err := c.notificationService.CreateNotification(ctx, grpcReq)
	if err != nil {
		return "", fmt.Errorf("failed to create notification: %w", err)
	}

	if !resp.Success {
		return "", fmt.Errorf("notification creation failed: %s", resp.Message)
	}

	return resp.NotificationId, nil
}

// SendSMS is a convenience method for sending SMS notifications
// Deprecated: Use SendSMSWithData for template-based SMS
func (c *Client) SendSMS(ctx context.Context, userID, phone, body string) (string, error) {
	c.logger.Debug(logging.General, logging.ExternalService, "Sending SMS notification", map[logging.ExtraKey]interface{}{
		"userId": userID,
		"phone":  phone,
	})

	return c.CreateNotification(ctx, &CreateNotificationRequest{
		UserID:         userID,
		Type:           pb.NotificationType_NOTIFICATION_TYPE_SMS,
		Priority:       pb.NotificationPriority_NOTIFICATION_PRIORITY_NORMAL,
		RecipientPhone: phone,
		Body:           body,
	})
}

// SMSRequest holds parameters for sending SMS with template + data
// This is the preferred way to send SMS - the notifier service handles
// provider-specific logic (template mapping, token conversion, etc.)
type SMSRequest struct {
	Phone    string            // Recipient phone number (required)
	Template string            // Template key (e.g., "verify", "welcome") - looked up in sms_templates table
	Data     map[string]string // Data dictionary (e.g., {"code": "123456"})
	Subject  string            // Notification subject/title shown in the notifier UI (optional)
	Body     string            // Plain-text message (optional). Shown as the notification body in
	// admin lists/details; for template-based sends it is the display text
	// (the provider message is resolved by the notifier), for free-text sends
	// it is the actual message text.
}

// SendSMSWithData sends SMS using template key and data dictionary
// The notifier service looks up the template in the database and handles
// provider-specific logic (Kavenegar lookup API, Twilio text, etc.)
//
// Example:
//
//	client.SendSMSWithData(ctx, &SMSRequest{
//	    Phone:    "+989123456789",
//	    Template: "verify",
//	    Data:     map[string]string{"code": "123456"},
//	})
func (c *Client) SendSMSWithData(ctx context.Context, req *SMSRequest) (string, error) {
	c.logger.Info(logging.General, logging.ExternalService, "Sending SMS with template and data", map[logging.ExtraKey]interface{}{
		"phone":    req.Phone,
		"template": req.Template,
		"data":     req.Data,
	})

	c.logger.Info(logging.General, logging.ExternalService, "========== SDK SendSMSWithData CALLED ==========", map[logging.ExtraKey]interface{}{
		"phone":       req.Phone,
		"template":    req.Template,
		"data":        req.Data,
		"data_nil":    req.Data == nil,
		"data_len":    len(req.Data),
		"entry_point": "START",
	})

	// Call the SendSMS gRPC method with template and tokens
	// Create the request first
	grpcReq := &pb.SendSMSRequest{
		To:       req.Phone,
		Template: req.Template,
		Subject:  req.Subject,
		Body:     req.Body,
	}
	
	// Explicitly set the Tokens field by creating a new map and copying values
	// This ensures proper initialization and avoids any reference issues
	if len(req.Data) > 0 {
		grpcReq.Tokens = make(map[string]string, len(req.Data))
		for k, v := range req.Data {
			grpcReq.Tokens[k] = v
		}
	}

	c.logger.Info(logging.General, logging.ExternalService, "========== gRPC REQUEST BUILT ==========", map[logging.ExtraKey]interface{}{
		"to":           grpcReq.To,
		"template":     grpcReq.Template,
		"tokens":       grpcReq.Tokens,
		"tokens_nil":   grpcReq.Tokens == nil,
		"tokens_len":   len(grpcReq.Tokens),
		"req_data":     req.Data,
		"req_data_nil": req.Data == nil,
		"req_data_len": len(req.Data),
	})

	resp, err := c.notificationService.SendSMS(ctx, grpcReq)
	if err != nil {
		c.logger.Error(logging.General, logging.ExternalService, "Failed to send SMS", map[logging.ExtraKey]interface{}{
			"error": err.Error(),
			"phone": req.Phone,
		})
		return "", fmt.Errorf("failed to send SMS: %w", err)
	}

	if !resp.Success {
		return "", fmt.Errorf("SMS send failed: %s", resp.Message)
	}

	return resp.MessageId, nil
}

// SendEmail is a convenience method for sending email notifications
func (c *Client) SendEmail(ctx context.Context, userID, email, subject, body string) (string, error) {
	c.logger.Debug(logging.General, logging.ExternalService, "Sending email notification", map[logging.ExtraKey]interface{}{
		"userId": userID,
		"email":  email,
	})

	return c.CreateNotification(ctx, &CreateNotificationRequest{
		UserID:         userID,
		Type:           pb.NotificationType_NOTIFICATION_TYPE_EMAIL,
		Priority:       pb.NotificationPriority_NOTIFICATION_PRIORITY_NORMAL,
		RecipientEmail: email,
		Subject:        subject,
		Body:           body,
	})
}

// SendPush is a convenience method for sending push notifications
func (c *Client) SendPush(ctx context.Context, userID, body string) (string, error) {
	return c.CreateNotification(ctx, &CreateNotificationRequest{
		UserID:   userID,
		Type:     pb.NotificationType_NOTIFICATION_TYPE_PUSH,
		Priority: pb.NotificationPriority_NOTIFICATION_PRIORITY_NORMAL,
		Body:     body,
	})
}

// SendInApp is a convenience method for sending in-app notifications
func (c *Client) SendInApp(ctx context.Context, userID, body string) (string, error) {
	return c.CreateNotification(ctx, &CreateNotificationRequest{
		UserID:   userID,
		Type:     pb.NotificationType_NOTIFICATION_TYPE_IN_APP,
		Priority: pb.NotificationPriority_NOTIFICATION_PRIORITY_NORMAL,
		Body:     body,
	})
}

// CreateBatchNotifications creates multiple notifications at once
func (c *Client) CreateBatchNotifications(ctx context.Context, requests []*CreateNotificationRequest) ([]string, error) {
	grpcReqs := make([]*pb.CreateNotificationRequest, len(requests))
	for i, req := range requests {
		grpcReqs[i] = &pb.CreateNotificationRequest{
			UserId:         req.UserID,
			Type:           req.Type,
			Priority:       req.Priority,
			RecipientEmail: req.RecipientEmail,
			RecipientPhone: req.RecipientPhone,
			RecipientId:    req.RecipientID,
			Subject:        req.Subject,
			Body:           req.Body,
			Metadata:       req.Metadata,
			TemplateId:     req.TemplateID,
		}

		if req.ScheduledAt != nil {
			grpcReqs[i].ScheduledAt = timestamppb.New(*req.ScheduledAt)
		}
	}

	resp, err := c.notificationService.CreateBatchNotifications(ctx, &pb.CreateBatchNotificationsRequest{
		Notifications: grpcReqs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create batch notifications: %w", err)
	}

	return resp.SuccessIds, nil
}

// GetUserNotifications retrieves notifications for a user
func (c *Client) GetUserNotifications(ctx context.Context, userID string, page, pageSize int32) ([]*pb.Notification, int64, error) {
	resp, err := c.notificationService.GetUserNotifications(ctx, &pb.GetUserNotificationsRequest{
		UserId:   userID,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user notifications: %w", err)
	}

	return resp.Notifications, resp.Total, nil
}

// GetUnreadNotifications retrieves unread notifications for a user
func (c *Client) GetUnreadNotifications(ctx context.Context, userID string, page, pageSize int32) ([]*pb.Notification, int64, error) {
	resp, err := c.notificationService.GetUnreadNotifications(ctx, &pb.GetUnreadNotificationsRequest{
		UserId:   userID,
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get unread notifications: %w", err)
	}

	return resp.Notifications, resp.Total, nil
}

// MarkAsRead marks a notification as read
func (c *Client) MarkAsRead(ctx context.Context, notificationID string) error {
	resp, err := c.notificationService.MarkAsRead(ctx, &pb.MarkAsReadRequest{
		NotificationId: notificationID,
	})
	if err != nil {
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("mark as read failed: %s", resp.Message)
	}

	return nil
}

// GetNotification retrieves a specific notification
func (c *Client) GetNotification(ctx context.Context, notificationID string) (*pb.Notification, error) {
	resp, err := c.notificationService.GetNotification(ctx, &pb.GetNotificationRequest{
		NotificationId: notificationID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get notification: %w", err)
	}

	return resp.Notification, nil
}

// StreamNotifications streams real-time notifications for a user
func (c *Client) StreamNotifications(ctx context.Context, userID string, handler func(*pb.Notification) error) error {
	stream, err := c.notificationService.StreamNotifications(ctx, &pb.StreamNotificationsRequest{
		UserId: userID,
	})
	if err != nil {
		return fmt.Errorf("failed to create notification stream: %w", err)
	}

	for {
		notification, err := stream.Recv()
		if err != nil {
			return fmt.Errorf("stream error: %w", err)
		}

		if err := handler(notification); err != nil {
			return fmt.Errorf("handler error: %w", err)
		}
	}
}

// Template methods

// CreateTemplate creates a new notification template
func (c *Client) CreateTemplate(ctx context.Context, req *pb.CreateTemplateRequest) (string, error) {
	resp, err := c.templateService.CreateTemplate(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to create template: %w", err)
	}

	if !resp.Success {
		return "", fmt.Errorf("template creation failed: %s", resp.Message)
	}

	return resp.TemplateId, nil
}

// GetTemplate retrieves a template by ID
func (c *Client) GetTemplate(ctx context.Context, templateID string) (*pb.Template, error) {
	resp, err := c.templateService.GetTemplate(ctx, &pb.GetTemplateRequest{
		TemplateId: templateID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	return resp.Template, nil
}

// GetAllTemplates retrieves all templates
func (c *Client) GetAllTemplates(ctx context.Context, page, pageSize int32) ([]*pb.Template, int64, error) {
	resp, err := c.templateService.GetAllTemplates(ctx, &pb.GetAllTemplatesRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get templates: %w", err)
	}

	return resp.Templates, resp.Total, nil
}

// Preference methods

// GetUserPreferences retrieves user notification preferences
func (c *Client) GetUserPreferences(ctx context.Context, userID string) ([]*pb.Preference, error) {
	resp, err := c.preferenceService.GetUserPreferences(ctx, &pb.GetUserPreferencesRequest{
		UserId: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get user preferences: %w", err)
	}

	return resp.Preferences, nil
}

// UpdatePreference updates a user's notification preference
func (c *Client) UpdatePreference(ctx context.Context, req *pb.UpdatePreferenceRequest) error {
	resp, err := c.preferenceService.UpdatePreference(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to update preference: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("preference update failed: %s", resp.Message)
	}

	return nil
}
