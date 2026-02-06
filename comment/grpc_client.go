package comment

import (
	"context"
	"fmt"
	"time"

	"github.com/minisource/go-common/grpcclient"
	"github.com/minisource/go-common/logging"
	"github.com/minisource/go-sdk/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// GRPCClient wraps the gRPC comment service client
type GRPCClient struct {
	grpcClient *grpcclient.Client
	// commentService pb.CommentServiceClient // Uncomment when proto is generated
	authClient *auth.Client
	logger     logging.Logger
	tenantID   string
}

// GRPCConfig holds gRPC client configuration
type GRPCConfig struct {
	Address     string        // gRPC server address (e.g., "comment:5010")
	Timeout     time.Duration // Default timeout for requests
	AuthClient  *auth.Client  // Auth client for service authentication
	TenantID    string        // Default tenant ID
	Logger      logging.Logger
	RetryConfig *grpcclient.RetryConfig
}

// NewGRPCClient creates a new gRPC comment client
func NewGRPCClient(ctx context.Context, cfg GRPCConfig) (*GRPCClient, error) {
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

	// Add auth interceptor if auth client is provided
	if cfg.AuthClient != nil {
		interceptors = append(interceptors, authInterceptor(cfg.AuthClient, cfg.Logger))
	}

	grpcClient, err := grpcclient.NewClient(ctx, grpcclient.Config{
		Target:       cfg.Address,
		ServiceName:  "comment-service",
		RetryConfig:  retryConfig,
		Logger:       cfg.Logger,
		Interceptors: interceptors,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC client: %w", err)
	}

	return &GRPCClient{
		grpcClient: grpcClient,
		// commentService: pb.NewCommentServiceClient(grpcClient.Conn()), // Uncomment when proto is generated
		authClient: cfg.AuthClient,
		logger:     cfg.Logger,
		tenantID:   cfg.TenantID,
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

		// Add token to metadata
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// Close closes the gRPC connection
func (c *GRPCClient) Close() error {
	if c.grpcClient != nil {
		return c.grpcClient.Close()
	}
	return nil
}

// SetTenantID sets the default tenant ID for requests
func (c *GRPCClient) SetTenantID(tenantID string) {
	c.tenantID = tenantID
}

// withTenant adds tenant ID to the context metadata
func (c *GRPCClient) withTenant(ctx context.Context, tenantID string) context.Context {
	if tenantID == "" {
		tenantID = c.tenantID
	}
	if tenantID != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "x-tenant-id", tenantID)
	}
	return ctx
}

// NOTE: The following methods are commented out until the proto files are generated
// Run `protoc --go_out=. --go-grpc_out=. proto/comment/v1/comment.proto` to generate

/*
// Create creates a new comment via gRPC
func (c *GRPCClient) Create(ctx context.Context, tenantID string, req CreateRequest) (*Comment, error) {
	ctx = c.withTenant(ctx, tenantID)

	resp, err := c.commentService.CreateComment(ctx, &pb.CreateCommentRequest{
		TenantId:     tenantID,
		EntityType:   req.EntityType,
		EntityId:     req.EntityID,
		Content:      req.Content,
		AuthorId:     req.AuthorID,
		AuthorName:   req.AuthorName,
		AuthorAvatar: req.AuthorAvatar,
		ParentId:     req.ParentID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return pbToComment(resp), nil
}

// Get retrieves a comment by ID via gRPC
func (c *GRPCClient) Get(ctx context.Context, tenantID, commentID string) (*Comment, error) {
	ctx = c.withTenant(ctx, tenantID)

	resp, err := c.commentService.GetComment(ctx, &pb.GetCommentRequest{
		TenantId: tenantID,
		Id:       commentID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}

	return pbToComment(resp), nil
}

// List lists comments for an entity via gRPC
func (c *GRPCClient) List(ctx context.Context, tenantID string, filter ListFilter) (*ListResponse, error) {
	ctx = c.withTenant(ctx, tenantID)

	resp, err := c.commentService.ListComments(ctx, &pb.ListCommentsRequest{
		TenantId:   tenantID,
		EntityType: filter.EntityType,
		EntityId:   filter.EntityID,
		ParentId:   filter.ParentID,
		Page:       int32(filter.Page),
		PerPage:    int32(filter.PerPage),
		SortBy:     filter.SortBy,
		SortOrder:  filter.SortOrder,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}

	comments := make([]Comment, len(resp.Comments))
	for i, c := range resp.Comments {
		comments[i] = *pbToComment(c)
	}

	return &ListResponse{
		Comments:   comments,
		Total:      resp.Total,
		Page:       int(resp.Page),
		PerPage:    int(resp.PerPage),
		TotalPages: int(resp.TotalPages),
	}, nil
}

// AddReaction adds a reaction to a comment via gRPC
func (c *GRPCClient) AddReaction(ctx context.Context, tenantID, commentID, userID, reactionType string) error {
	ctx = c.withTenant(ctx, tenantID)

	_, err := c.commentService.AddReaction(ctx, &pb.AddReactionRequest{
		TenantId:     tenantID,
		CommentId:    commentID,
		UserId:       userID,
		ReactionType: reactionType,
	})
	if err != nil {
		return fmt.Errorf("failed to add reaction: %w", err)
	}

	return nil
}

// GetCount gets the comment count for an entity via gRPC
func (c *GRPCClient) GetCount(ctx context.Context, tenantID, entityType, entityID string) (int64, error) {
	ctx = c.withTenant(ctx, tenantID)

	resp, err := c.commentService.GetCommentCount(ctx, &pb.GetCommentCountRequest{
		TenantId:   tenantID,
		EntityType: entityType,
		EntityId:   entityID,
	})
	if err != nil {
		return 0, fmt.Errorf("failed to get comment count: %w", err)
	}

	return resp.Count, nil
}

// pbToComment converts a protobuf Comment to the domain Comment
func pbToComment(pb *pb.Comment) *Comment {
	if pb == nil {
		return nil
	}

	var createdAt, updatedAt time.Time
	if pb.CreatedAt != nil {
		createdAt = pb.CreatedAt.AsTime()
	}
	if pb.UpdatedAt != nil {
		updatedAt = pb.UpdatedAt.AsTime()
	}

	attachments := make([]Attachment, len(pb.Attachments))
	for i, a := range pb.Attachments {
		attachments[i] = Attachment{
			ID:          a.Id,
			Filename:    a.Filename,
			URL:         a.Url,
			ContentType: a.ContentType,
			Size:        a.Size,
		}
	}

	reactions := make(map[string]int)
	for k, v := range pb.Reactions {
		reactions[k] = int(v)
	}

	return &Comment{
		ID:           pb.Id,
		TenantID:     pb.TenantId,
		EntityType:   pb.EntityType,
		EntityID:     pb.EntityId,
		Content:      pb.Content,
		AuthorID:     pb.AuthorId,
		AuthorName:   pb.AuthorName,
		AuthorAvatar: pb.AuthorAvatar,
		ParentID:     pb.ParentId,
		Depth:        int(pb.Depth),
		Mentions:     pb.Mentions,
		Attachments:  attachments,
		Reactions:    reactions,
		ReplyCount:   int(pb.ReplyCount),
		IsEdited:     pb.IsEdited,
		IsDeleted:    pb.IsDeleted,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}
}
*/
