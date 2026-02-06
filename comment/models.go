package comment

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// Errors
var (
	ErrCommentNotFound = errors.New("comment not found")
	ErrUnauthorized    = errors.New("unauthorized")
)

// CommentStatus represents the moderation status of a comment
type CommentStatus string

const (
	StatusPending  CommentStatus = "pending"
	StatusApproved CommentStatus = "approved"
	StatusRejected CommentStatus = "rejected"
	StatusSpam     CommentStatus = "spam"
)

// ReactionType represents the type of reaction
type ReactionType string

const (
	ReactionLike    ReactionType = "like"
	ReactionDislike ReactionType = "dislike"
	ReactionLove    ReactionType = "love"
	ReactionHaha    ReactionType = "haha"
	ReactionWow     ReactionType = "wow"
	ReactionSad     ReactionType = "sad"
	ReactionAngry   ReactionType = "angry"
)

// Comment represents a comment from the comment service
type Comment struct {
	ID           string  `json:"id"`
	TenantID     string  `json:"tenantId"`
	ResourceType string  `json:"resourceType"`
	ResourceID   string  `json:"resourceId"`
	ParentID     *string `json:"parentId,omitempty"`
	RootID       *string `json:"rootId,omitempty"`

	// Author info
	AuthorID     string `json:"authorId"`
	AuthorName   string `json:"authorName"`
	AuthorEmail  string `json:"authorEmail,omitempty"`
	AuthorAvatar string `json:"authorAvatar,omitempty"`
	IsAnonymous  bool   `json:"isAnonymous"`

	// Content
	Content     string       `json:"content"`
	ContentHTML string       `json:"contentHtml,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`

	// Moderation
	Status          CommentStatus `json:"status"`
	ModeratedBy     string        `json:"moderatedBy,omitempty"`
	ModeratedAt     *time.Time    `json:"moderatedAt,omitempty"`
	RejectionReason string        `json:"rejectionReason,omitempty"`
	ReportCount     int           `json:"reportCount"`

	// Features
	IsPinned bool       `json:"isPinned"`
	IsEdited bool       `json:"isEdited"`
	PinnedAt *time.Time `json:"pinnedAt,omitempty"`

	// Stats
	ReplyCount     int            `json:"replyCount"`
	LikeCount      int            `json:"likeCount"`
	DislikeCount   int            `json:"dislikeCount"`
	ReactionCounts map[string]int `json:"reactionCounts,omitempty"`

	// Metadata
	Metadata map[string]any `json:"metadata,omitempty"`

	// Timestamps
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"deletedAt,omitempty"`
	IsDeleted bool       `json:"isDeleted"`

	// Depth for nested replies
	Depth int `json:"depth"`
}

// Attachment represents a file attached to a comment
type Attachment struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	URL        string    `json:"url"`
	Filename   string    `json:"filename"`
	Size       int64     `json:"size"`
	MimeType   string    `json:"mimeType"`
	UploadedAt time.Time `json:"uploadedAt"`
}

// CreateCommentRequest represents the request to create a new comment
type CreateCommentRequest struct {
	TenantID     string         `json:"tenantId"`
	ResourceType string         `json:"resourceType"`
	ResourceID   string         `json:"resourceId"`
	ParentID     string         `json:"parentId,omitempty"`
	Content      string         `json:"content"`
	AuthorName   string         `json:"authorName,omitempty"`
	IsAnonymous  bool           `json:"isAnonymous,omitempty"`
	Attachments  []Attachment   `json:"attachments,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// UpdateCommentRequest represents the request to update a comment
type UpdateCommentRequest struct {
	Content     string       `json:"content"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

// ListCommentsRequest represents query parameters for listing comments
type ListCommentsRequest struct {
	TenantID       string        `json:"tenantId"`
	ResourceType   string        `json:"resourceType"`
	ResourceID     string        `json:"resourceId"`
	ParentID       string        `json:"parentId,omitempty"`
	Status         CommentStatus `json:"status,omitempty"`
	AuthorID       string        `json:"authorId,omitempty"`
	SortBy         string        `json:"sortBy,omitempty"`    // created_at, like_count, reply_count
	SortOrder      string        `json:"sortOrder,omitempty"` // asc, desc
	Page           int           `json:"page,omitempty"`
	PageSize       int           `json:"pageSize,omitempty"`
	IncludeDeleted bool          `json:"includeDeleted,omitempty"`
}

// ToQueryParams converts request to URL query params
func (r ListCommentsRequest) ToQueryParams() string {
	params := url.Values{}
	if r.TenantID != "" {
		params.Set("tenant_id", r.TenantID)
	}
	if r.ResourceType != "" {
		params.Set("resource_type", r.ResourceType)
	}
	if r.ResourceID != "" {
		params.Set("resource_id", r.ResourceID)
	}
	if r.ParentID != "" {
		params.Set("parent_id", r.ParentID)
	}
	if r.Status != "" {
		params.Set("status", string(r.Status))
	}
	if r.AuthorID != "" {
		params.Set("author_id", r.AuthorID)
	}
	if r.SortBy != "" {
		params.Set("sort_by", r.SortBy)
	}
	if r.SortOrder != "" {
		params.Set("sort_order", r.SortOrder)
	}
	if r.Page > 0 {
		params.Set("page", strconv.Itoa(r.Page))
	}
	if r.PageSize > 0 {
		params.Set("page_size", strconv.Itoa(r.PageSize))
	}
	if r.IncludeDeleted {
		params.Set("include_deleted", "true")
	}
	return params.Encode()
}

// ListCommentsResponse represents paginated comments response
type ListCommentsResponse struct {
	Comments   []*Comment `json:"comments"`
	Total      int64      `json:"total"`
	Page       int        `json:"page"`
	PageSize   int        `json:"pageSize"`
	TotalPages int        `json:"totalPages"`
}

// RepliesResponse represents replies response
type RepliesResponse struct {
	Replies []*Comment `json:"replies"`
	Total   int64      `json:"total"`
}

// CommentStats represents statistics for a resource
type CommentStats struct {
	TotalComments     int64            `json:"totalComments"`
	ApprovedCount     int64            `json:"approvedCount"`
	PendingCount      int64            `json:"pendingCount"`
	RejectedCount     int64            `json:"rejectedCount"`
	ReactionBreakdown map[string]int64 `json:"reactionBreakdown,omitempty"`
}

// CommentWithReplies represents a comment with its replies (for nested display)
type CommentWithReplies struct {
	Comment *Comment              `json:"comment"`
	Replies []*CommentWithReplies `json:"replies,omitempty"`
}

// String returns a string representation
func (c *Comment) String() string {
	return fmt.Sprintf("Comment{ID: %s, Content: %s...}", c.ID, truncate(c.Content, 50))
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
