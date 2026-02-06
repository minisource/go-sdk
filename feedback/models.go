package feedback

import "time"

// FeedbackStatus represents the status of feedback
type FeedbackStatus string

const (
	FeedbackStatusPending     FeedbackStatus = "pending"
	FeedbackStatusApproved    FeedbackStatus = "approved"
	FeedbackStatusRejected    FeedbackStatus = "rejected"
	FeedbackStatusUnderReview FeedbackStatus = "under_review"
	FeedbackStatusPlanned     FeedbackStatus = "planned"
	FeedbackStatusInProgress  FeedbackStatus = "in_progress"
	FeedbackStatusCompleted   FeedbackStatus = "completed"
	FeedbackStatusClosed      FeedbackStatus = "closed"
)

// VoteType represents the type of vote
type VoteType string

const (
	VoteTypeUp   VoteType = "up"
	VoteTypeDown VoteType = "down"
)

// SubscriptionType represents the type of subscription notification
type SubscriptionType string

const (
	SubscriptionTypeNewFeedback      SubscriptionType = "new_feedback"
	SubscriptionTypeFeedbackUpdate   SubscriptionType = "feedback_update"
	SubscriptionTypeStatusChange     SubscriptionType = "status_change"
	SubscriptionTypeNewComment       SubscriptionType = "new_comment"
	SubscriptionTypeOfficialResponse SubscriptionType = "official_response"
	SubscriptionTypeAll              SubscriptionType = "all"
)

// Feedback represents a feedback item
type Feedback struct {
	ID               string            `json:"id"`
	TenantID         string            `json:"tenantId"`
	Title            string            `json:"title"`
	Description      string            `json:"description"`
	CategoryID       string            `json:"categoryId,omitempty"`
	Tags             []string          `json:"tags,omitempty"`
	Status           FeedbackStatus    `json:"status"`
	AuthorID         string            `json:"authorId"`
	AuthorName       string            `json:"authorName"`
	Upvotes          int               `json:"upvotes"`
	Downvotes        int               `json:"downvotes"`
	VoteScore        int               `json:"voteScore"`
	CommentCount     int               `json:"commentCount"`
	ViewCount        int               `json:"viewCount"`
	Attachments      []Attachment      `json:"attachments,omitempty"`
	OfficialResponse *OfficialResponse `json:"officialResponse,omitempty"`
	Category         *Category         `json:"category,omitempty"`
	UserVote         *VoteType         `json:"userVote,omitempty"`
	IsSubscribed     bool              `json:"isSubscribed"`
	CreatedAt        time.Time         `json:"createdAt"`
	UpdatedAt        time.Time         `json:"updatedAt"`
}

// Attachment represents a file attachment
type Attachment struct {
	Name      string `json:"name"`
	StorageID string `json:"storageId"`
	URL       string `json:"url"`
	Size      int64  `json:"size"`
	MimeType  string `json:"mimeType"`
}

// OfficialResponse represents an official response to feedback
type OfficialResponse struct {
	Content         string    `json:"content"`
	RespondedBy     string    `json:"respondedBy"`
	RespondedByName string    `json:"respondedByName"`
	RespondedAt     time.Time `json:"respondedAt"`
}

// Category represents a feedback category
type Category struct {
	ID            string     `json:"id"`
	TenantID      string     `json:"tenantId"`
	Name          string     `json:"name"`
	Slug          string     `json:"slug"`
	Description   string     `json:"description,omitempty"`
	Color         string     `json:"color,omitempty"`
	Icon          string     `json:"icon,omitempty"`
	SortOrder     int        `json:"sortOrder"`
	IsActive      bool       `json:"isActive"`
	FeedbackCount int        `json:"feedbackCount"`
	ParentID      string     `json:"parentId,omitempty"`
	Children      []Category `json:"children,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

// CreateFeedbackRequest represents a request to create feedback
type CreateFeedbackRequest struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	CategoryID  string       `json:"categoryId,omitempty"`
	Tags        []string     `json:"tags,omitempty"`
	IsAnonymous bool         `json:"isAnonymous,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

// UpdateFeedbackRequest represents a request to update feedback
type UpdateFeedbackRequest struct {
	Title       *string  `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	CategoryID  *string  `json:"categoryId,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

// VoteRequest represents a vote request
type VoteRequest struct {
	VoteType VoteType `json:"voteType"`
}

// FeedbackFilter represents filters for listing feedback
type FeedbackFilter struct {
	Status     FeedbackStatus `json:"status,omitempty"`
	CategoryID string         `json:"category_id,omitempty"`
	AuthorID   string         `json:"author_id,omitempty"`
	Tags       []string       `json:"tags,omitempty"`
	Search     string         `json:"search,omitempty"`
	SortBy     string         `json:"sort_by,omitempty"`    // new, top, trending, most_commented
	SortOrder  string         `json:"sort_order,omitempty"` // asc, desc
	Page       int            `json:"page,omitempty"`
	PerPage    int            `json:"per_page,omitempty"`
}

// FeedbackListResponse represents a paginated list of feedback
type FeedbackListResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Items      []Feedback `json:"items"`
		Page       int        `json:"page"`
		PerPage    int        `json:"perPage"`
		TotalCount int64      `json:"totalCount"`
		HasMore    bool       `json:"hasMore"`
	} `json:"data"`
}

// FeedbackStats represents feedback statistics
type FeedbackStats struct {
	TotalFeedback      int64            `json:"totalFeedback"`
	TotalComments      int64            `json:"totalComments"`
	TotalVotes         int64            `json:"totalVotes"`
	FeedbackByStatus   map[string]int64 `json:"feedbackByStatus"`
	FeedbackByCategory map[string]int64 `json:"feedbackByCategory"`
	TopContributors    []Contributor    `json:"topContributors"`
	RecentActivity     int64            `json:"recentActivity"`
}

// Contributor represents a feedback contributor
type Contributor struct {
	UserID        string `json:"userId"`
	UserName      string `json:"userName"`
	FeedbackCount int    `json:"feedbackCount"`
	VoteCount     int    `json:"voteCount"`
}

// CreateCategoryRequest represents a request to create a category
type CreateCategoryRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug,omitempty"`
	Description string `json:"description,omitempty"`
	Color       string `json:"color,omitempty"`
	Icon        string `json:"icon,omitempty"`
	ParentID    string `json:"parentId,omitempty"`
	SortOrder   int    `json:"sortOrder,omitempty"`
}

// UpdateCategoryRequest represents a request to update a category
type UpdateCategoryRequest struct {
	Name        *string `json:"name,omitempty"`
	Slug        *string `json:"slug,omitempty"`
	Description *string `json:"description,omitempty"`
	Color       *string `json:"color,omitempty"`
	Icon        *string `json:"icon,omitempty"`
	ParentID    *string `json:"parentId,omitempty"`
	SortOrder   *int    `json:"sortOrder,omitempty"`
	IsActive    *bool   `json:"isActive,omitempty"`
}

// Subscription represents a subscription
type Subscription struct {
	ID           string             `json:"id"`
	UserID       string             `json:"userId"`
	FeedbackID   string             `json:"feedbackId,omitempty"`
	CategoryID   string             `json:"categoryId,omitempty"`
	SubscribeAll bool               `json:"subscribeAll"`
	Types        []SubscriptionType `json:"types"`
	EmailEnabled bool               `json:"emailEnabled"`
	PushEnabled  bool               `json:"pushEnabled"`
	CreatedAt    time.Time          `json:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt"`
}

// SubscribeRequest represents a subscription request
type SubscribeRequest struct {
	FeedbackID   string             `json:"feedbackId,omitempty"`
	CategoryID   string             `json:"categoryId,omitempty"`
	SubscribeAll bool               `json:"subscribeAll,omitempty"`
	Types        []SubscriptionType `json:"types,omitempty"`
	EmailEnabled bool               `json:"emailEnabled,omitempty"`
	PushEnabled  bool               `json:"pushEnabled,omitempty"`
}

// UpdateSubscriptionRequest represents a request to update subscription
type UpdateSubscriptionRequest struct {
	Types        []SubscriptionType `json:"types,omitempty"`
	EmailEnabled *bool              `json:"emailEnabled,omitempty"`
	PushEnabled  *bool              `json:"pushEnabled,omitempty"`
}

// SubscriptionStatus represents subscription status for a feedback
type SubscriptionStatus struct {
	IsSubscribed bool               `json:"isSubscribed"`
	Types        []SubscriptionType `json:"types,omitempty"`
}

// DashboardStats represents admin dashboard statistics
type DashboardStats struct {
	TotalFeedback    int64            `json:"totalFeedback"`
	PendingFeedback  int64            `json:"pendingFeedback"`
	ApprovedFeedback int64            `json:"approvedFeedback"`
	RejectedFeedback int64            `json:"rejectedFeedback"`
	TotalUsers       int64            `json:"totalUsers"`
	TotalVotes       int64            `json:"totalVotes"`
	FeedbackByStatus map[string]int64 `json:"feedbackByStatus"`
	RecentFeedback   []Feedback       `json:"recentFeedback"`
}

// Setting represents a setting
type Setting struct {
	ID          string      `json:"id"`
	TenantID    string      `json:"tenantId"`
	Key         string      `json:"key"`
	Value       interface{} `json:"value"`
	Type        string      `json:"type"` // string, number, boolean, json
	Description string      `json:"description,omitempty"`
	IsPublic    bool        `json:"isPublic"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
}

// UpdateSettingRequest represents a request to update a setting
type UpdateSettingRequest struct {
	Key         string      `json:"key"`
	Value       interface{} `json:"value"`
	Type        string      `json:"type,omitempty"`
	Description string      `json:"description,omitempty"`
	IsPublic    *bool       `json:"isPublic,omitempty"`
}
