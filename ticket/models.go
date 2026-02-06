package ticket

import "time"

// TicketStatus represents the status of a ticket
type TicketStatus string

const (
	TicketStatusOpen       TicketStatus = "open"
	TicketStatusInProgress TicketStatus = "in_progress"
	TicketStatusPending    TicketStatus = "pending"
	TicketStatusOnHold     TicketStatus = "on_hold"
	TicketStatusResolved   TicketStatus = "resolved"
	TicketStatusClosed     TicketStatus = "closed"
	TicketStatusReopened   TicketStatus = "reopened"
	TicketStatusEscalated  TicketStatus = "escalated"
	TicketStatusCancelled  TicketStatus = "cancelled"
)

// TicketPriority represents the priority of a ticket
type TicketPriority string

const (
	TicketPriorityLow      TicketPriority = "low"
	TicketPriorityMedium   TicketPriority = "medium"
	TicketPriorityHigh     TicketPriority = "high"
	TicketPriorityUrgent   TicketPriority = "urgent"
	TicketPriorityCritical TicketPriority = "critical"
)

// TicketType represents the type of ticket
type TicketType string

const (
	TicketTypeQuestion       TicketType = "question"
	TicketTypeIncident       TicketType = "incident"
	TicketTypeProblem        TicketType = "problem"
	TicketTypeFeatureRequest TicketType = "feature_request"
	TicketTypeBug            TicketType = "bug"
	TicketTypeTask           TicketType = "task"
	TicketTypeComplaint      TicketType = "complaint"
	TicketTypeFeedback       TicketType = "feedback"
)

// TicketSource represents the source of a ticket
type TicketSource string

const (
	TicketSourceWeb      TicketSource = "web"
	TicketSourceEmail    TicketSource = "email"
	TicketSourceAPI      TicketSource = "api"
	TicketSourcePhone    TicketSource = "phone"
	TicketSourceChat     TicketSource = "chat"
	TicketSourceMobile   TicketSource = "mobile"
	TicketSourceInternal TicketSource = "internal"
)

// MessageType represents the type of ticket message
type MessageType string

const (
	MessageTypeReply        MessageType = "reply"
	MessageTypeInternalNote MessageType = "internal_note"
	MessageTypeSystem       MessageType = "system"
	MessageTypeAutoReply    MessageType = "auto_reply"
)

// AgentRole represents the role of an agent
type AgentRole string

const (
	AgentRoleAgent      AgentRole = "agent"
	AgentRoleSupervisor AgentRole = "supervisor"
	AgentRoleManager    AgentRole = "manager"
	AgentRoleAdmin      AgentRole = "admin"
)

// AgentStatus represents the status of an agent
type AgentStatus string

const (
	AgentStatusOnline  AgentStatus = "online"
	AgentStatusOffline AgentStatus = "offline"
	AgentStatusBusy    AgentStatus = "busy"
	AgentStatusAway    AgentStatus = "away"
)

// AutoAssignType represents the auto-assignment strategy
type AutoAssignType string

const (
	AutoAssignRoundRobin AutoAssignType = "round_robin"
	AutoAssignLeastBusy  AutoAssignType = "least_busy"
	AutoAssignRandom     AutoAssignType = "random"
)

// Ticket represents a support ticket
type Ticket struct {
	ID                 string         `json:"id"`
	TenantID           string         `json:"tenantId"`
	TicketNumber       string         `json:"ticketNumber"`
	Subject            string         `json:"subject"`
	Description        string         `json:"description"`
	Type               TicketType     `json:"type"`
	Priority           TicketPriority `json:"priority"`
	Status             TicketStatus   `json:"status"`
	Source             TicketSource   `json:"source"`
	CustomerID         string         `json:"customerId"`
	CustomerName       string         `json:"customerName"`
	CustomerEmail      string         `json:"customerEmail"`
	DepartmentID       string         `json:"departmentId,omitempty"`
	CategoryID         string         `json:"categoryId,omitempty"`
	AssignedToID       string         `json:"assignedToId,omitempty"`
	SLAPolicyID        string         `json:"slaPolicyId,omitempty"`
	FirstResponseDue   *time.Time     `json:"firstResponseDue,omitempty"`
	ResolutionDue      *time.Time     `json:"resolutionDue,omitempty"`
	SLABreached        bool           `json:"slaBreached"`
	Tags               []string       `json:"tags,omitempty"`
	Attachments        []Attachment   `json:"attachments,omitempty"`
	CustomFields       map[string]any `json:"customFields,omitempty"`
	CCEmails           []string       `json:"ccEmails,omitempty"`
	MessageCount       int            `json:"messageCount"`
	SatisfactionRating *int           `json:"satisfactionRating,omitempty"`
	Metadata           map[string]any `json:"metadata,omitempty"`
	CreatedAt          time.Time      `json:"createdAt"`
	UpdatedAt          time.Time      `json:"updatedAt"`
	ResolvedAt         *time.Time     `json:"resolvedAt,omitempty"`
	ClosedAt           *time.Time     `json:"closedAt,omitempty"`
}

// Attachment represents a file attachment
type Attachment struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Size     int64  `json:"size"`
	MimeType string `json:"mimeType"`
}

// TicketMessage represents a message in a ticket
type TicketMessage struct {
	ID          string       `json:"id"`
	TicketID    string       `json:"ticketId"`
	Type        MessageType  `json:"type"`
	Content     string       `json:"content"`
	SenderType  string       `json:"senderType"` // customer, agent, system
	SenderID    string       `json:"senderId"`
	SenderName  string       `json:"senderName"`
	Attachments []Attachment `json:"attachments,omitempty"`
	IsPrivate   bool         `json:"isPrivate"`
	CreatedAt   time.Time    `json:"createdAt"`
}

// TicketHistory represents a history entry for a ticket
type TicketHistory struct {
	ID        string         `json:"id"`
	TicketID  string         `json:"ticketId"`
	Action    string         `json:"action"`
	Field     string         `json:"field,omitempty"`
	OldValue  string         `json:"oldValue,omitempty"`
	NewValue  string         `json:"newValue,omitempty"`
	ChangedBy string         `json:"changedBy"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"createdAt"`
}

// Department represents a support department
type Department struct {
	ID              string         `json:"id"`
	TenantID        string         `json:"tenantId"`
	Name            string         `json:"name"`
	Description     string         `json:"description,omitempty"`
	Email           string         `json:"email,omitempty"`
	ParentID        string         `json:"parentId,omitempty"`
	ManagerID       string         `json:"managerId,omitempty"`
	AgentIDs        []string       `json:"agentIds,omitempty"`
	AutoAssign      bool           `json:"autoAssign"`
	AutoAssignType  AutoAssignType `json:"autoAssignType,omitempty"`
	DefaultPriority TicketPriority `json:"defaultPriority,omitempty"`
	SLAPolicyID     string         `json:"slaPolicyId,omitempty"`
	Color           string         `json:"color,omitempty"`
	Icon            string         `json:"icon,omitempty"`
	Order           int            `json:"order"`
	IsActive        bool           `json:"isActive"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
}

// Category represents a ticket category
type Category struct {
	ID              string         `json:"id"`
	TenantID        string         `json:"tenantId"`
	Name            string         `json:"name"`
	Description     string         `json:"description,omitempty"`
	ParentID        string         `json:"parentId,omitempty"`
	DepartmentID    string         `json:"departmentId,omitempty"`
	DefaultPriority TicketPriority `json:"defaultPriority,omitempty"`
	Icon            string         `json:"icon,omitempty"`
	Color           string         `json:"color,omitempty"`
	Order           int            `json:"order"`
	IsPublic        bool           `json:"isPublic"`
	IsActive        bool           `json:"isActive"`
	CreatedAt       time.Time      `json:"createdAt"`
	UpdatedAt       time.Time      `json:"updatedAt"`
}

// Agent represents a support agent
type Agent struct {
	ID              string      `json:"id"`
	TenantID        string      `json:"tenantId"`
	UserID          string      `json:"userId"`
	Name            string      `json:"name"`
	Email           string      `json:"email"`
	Phone           string      `json:"phone,omitempty"`
	Role            AgentRole   `json:"role"`
	Status          AgentStatus `json:"status"`
	DepartmentIDs   []string    `json:"departmentIds,omitempty"`
	TeamID          string      `json:"teamId,omitempty"`
	MaxTickets      int         `json:"maxTickets"`
	CurrentTickets  int         `json:"currentTickets"`
	Skills          []string    `json:"skills,omitempty"`
	Languages       []string    `json:"languages,omitempty"`
	AvgResponseTime float64     `json:"avgResponseTime,omitempty"`
	AvgRating       float64     `json:"avgRating,omitempty"`
	IsActive        bool        `json:"isActive"`
	CreatedAt       time.Time   `json:"createdAt"`
	UpdatedAt       time.Time   `json:"updatedAt"`
}

// SLAPolicy represents an SLA policy
type SLAPolicy struct {
	ID               string        `json:"id"`
	TenantID         string        `json:"tenantId"`
	Name             string        `json:"name"`
	Description      string        `json:"description,omitempty"`
	IsDefault        bool          `json:"isDefault"`
	Priorities       []SLAPriority `json:"priorities"`
	UseBusinessHours bool          `json:"useBusinessHours"`
	BusinessHoursID  string        `json:"businessHoursId,omitempty"`
	IsActive         bool          `json:"isActive"`
	CreatedAt        time.Time     `json:"createdAt"`
	UpdatedAt        time.Time     `json:"updatedAt"`
}

// SLAPriority represents SLA settings for a priority level
type SLAPriority struct {
	Priority            TicketPriority `json:"priority"`
	FirstResponseMins   int            `json:"firstResponseMins"`
	ResolutionMins      int            `json:"resolutionMins"`
	NextResponseMins    int            `json:"nextResponseMins"`
	EscalationEnabled   bool           `json:"escalationEnabled"`
	EscalationAfterMins int            `json:"escalationAfterMins,omitempty"`
}

// CannedResponse represents a canned response template
type CannedResponse struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenantId"`
	Title        string    `json:"title"`
	Content      string    `json:"content"`
	Shortcut     string    `json:"shortcut,omitempty"`
	Category     string    `json:"category,omitempty"`
	Tags         []string  `json:"tags,omitempty"`
	IsGlobal     bool      `json:"isGlobal"`
	DepartmentID string    `json:"departmentId,omitempty"`
	IsActive     bool      `json:"isActive"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// TicketStats represents ticket statistics
type TicketStats struct {
	TotalTickets      int64            `json:"totalTickets"`
	OpenTickets       int64            `json:"openTickets"`
	PendingTickets    int64            `json:"pendingTickets"`
	ResolvedTickets   int64            `json:"resolvedTickets"`
	ClosedTickets     int64            `json:"closedTickets"`
	UnassignedTickets int64            `json:"unassignedTickets"`
	SLABreached       int64            `json:"slaBreached"`
	ByPriority        map[string]int64 `json:"byPriority"`
	ByDepartment      map[string]int64 `json:"byDepartment"`
	ByType            map[string]int64 `json:"byType"`
	AvgResponseTime   float64          `json:"avgResponseTime"`
	AvgResolutionTime float64          `json:"avgResolutionTime"`
	AvgSatisfaction   float64          `json:"avgSatisfaction"`
}

// DashboardStats represents admin dashboard statistics
type DashboardStats struct {
	TotalTickets      int64            `json:"totalTickets"`
	OpenTickets       int64            `json:"openTickets"`
	PendingTickets    int64            `json:"pendingTickets"`
	ResolvedTickets   int64            `json:"resolvedTickets"`
	UnassignedTickets int64            `json:"unassignedTickets"`
	SLABreached       int64            `json:"slaBreached"`
	DueSoon           int64            `json:"dueSoon"`
	ByPriority        map[string]int64 `json:"byPriority"`
	ByStatus          map[string]int64 `json:"byStatus"`
	AvgResponseTime   float64          `json:"avgResponseTime"`
	AvgResolutionTime float64          `json:"avgResolutionTime"`
}

// ======================================
// Request Types
// ======================================

// CreateTicketRequest represents a request to create a ticket
type CreateTicketRequest struct {
	Subject      string         `json:"subject"`
	Description  string         `json:"description"`
	Type         TicketType     `json:"type,omitempty"`
	Priority     TicketPriority `json:"priority,omitempty"`
	Source       TicketSource   `json:"source,omitempty"`
	DepartmentID string         `json:"departmentId,omitempty"`
	CategoryID   string         `json:"categoryId,omitempty"`
	Tags         []string       `json:"tags,omitempty"`
	CustomFields map[string]any `json:"customFields,omitempty"`
	Attachments  []Attachment   `json:"attachments,omitempty"`
	CCEmails     []string       `json:"ccEmails,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// UpdateTicketRequest represents a request to update a ticket
type UpdateTicketRequest struct {
	Subject      *string         `json:"subject,omitempty"`
	Description  *string         `json:"description,omitempty"`
	Type         *TicketType     `json:"type,omitempty"`
	Priority     *TicketPriority `json:"priority,omitempty"`
	DepartmentID *string         `json:"departmentId,omitempty"`
	CategoryID   *string         `json:"categoryId,omitempty"`
	Tags         []string        `json:"tags,omitempty"`
	CustomFields map[string]any  `json:"customFields,omitempty"`
	CCEmails     []string        `json:"ccEmails,omitempty"`
}

// ChangeStatusRequest represents a request to change ticket status
type ChangeStatusRequest struct {
	Status  TicketStatus `json:"status"`
	Comment string       `json:"comment,omitempty"`
}

// AssignTicketRequest represents a request to assign a ticket
type AssignTicketRequest struct {
	AssigneeID string `json:"assigneeId"`
	Comment    string `json:"comment,omitempty"`
}

// TransferTicketRequest represents a request to transfer a ticket
type TransferTicketRequest struct {
	DepartmentID string `json:"departmentId"`
	AssigneeID   string `json:"assigneeId,omitempty"`
	Comment      string `json:"comment,omitempty"`
}

// RateTicketRequest represents a request to rate a ticket
type RateTicketRequest struct {
	Rating  int    `json:"rating"` // 1-5
	Comment string `json:"comment,omitempty"`
}

// CreateMessageRequest represents a request to create a ticket message
type CreateMessageRequest struct {
	Content     string       `json:"content"`
	Type        MessageType  `json:"type,omitempty"`
	IsPrivate   bool         `json:"isPrivate,omitempty"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

// CreateAgentRequest represents a request to create an agent
type CreateAgentRequest struct {
	UserID        string    `json:"userId"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone,omitempty"`
	Role          AgentRole `json:"role,omitempty"`
	DepartmentIDs []string  `json:"departmentIds,omitempty"`
	TeamID        string    `json:"teamId,omitempty"`
	MaxTickets    int       `json:"maxTickets,omitempty"`
	Skills        []string  `json:"skills,omitempty"`
	Languages     []string  `json:"languages,omitempty"`
}

// UpdateAgentRequest represents a request to update an agent
type UpdateAgentRequest struct {
	Name          *string    `json:"name,omitempty"`
	Email         *string    `json:"email,omitempty"`
	Phone         *string    `json:"phone,omitempty"`
	Role          *AgentRole `json:"role,omitempty"`
	DepartmentIDs []string   `json:"departmentIds,omitempty"`
	TeamID        *string    `json:"teamId,omitempty"`
	MaxTickets    *int       `json:"maxTickets,omitempty"`
	Skills        []string   `json:"skills,omitempty"`
	Languages     []string   `json:"languages,omitempty"`
}

// CreateDepartmentRequest represents a request to create a department
type CreateDepartmentRequest struct {
	Name            string         `json:"name"`
	Description     string         `json:"description,omitempty"`
	Email           string         `json:"email,omitempty"`
	ParentID        string         `json:"parentId,omitempty"`
	ManagerID       string         `json:"managerId,omitempty"`
	AutoAssign      bool           `json:"autoAssign,omitempty"`
	AutoAssignType  AutoAssignType `json:"autoAssignType,omitempty"`
	DefaultPriority TicketPriority `json:"defaultPriority,omitempty"`
	SLAPolicyID     string         `json:"slaPolicyId,omitempty"`
	Color           string         `json:"color,omitempty"`
	Icon            string         `json:"icon,omitempty"`
	Order           int            `json:"order,omitempty"`
}

// UpdateDepartmentRequest represents a request to update a department
type UpdateDepartmentRequest struct {
	Name            *string         `json:"name,omitempty"`
	Description     *string         `json:"description,omitempty"`
	Email           *string         `json:"email,omitempty"`
	ParentID        *string         `json:"parentId,omitempty"`
	ManagerID       *string         `json:"managerId,omitempty"`
	AutoAssign      *bool           `json:"autoAssign,omitempty"`
	AutoAssignType  *AutoAssignType `json:"autoAssignType,omitempty"`
	DefaultPriority *TicketPriority `json:"defaultPriority,omitempty"`
	SLAPolicyID     *string         `json:"slaPolicyId,omitempty"`
	Color           *string         `json:"color,omitempty"`
	Icon            *string         `json:"icon,omitempty"`
	Order           *int            `json:"order,omitempty"`
	IsActive        *bool           `json:"isActive,omitempty"`
}

// CreateCategoryRequest represents a request to create a category
type CreateCategoryRequest struct {
	Name            string         `json:"name"`
	Description     string         `json:"description,omitempty"`
	ParentID        string         `json:"parentId,omitempty"`
	DepartmentID    string         `json:"departmentId,omitempty"`
	DefaultPriority TicketPriority `json:"defaultPriority,omitempty"`
	Icon            string         `json:"icon,omitempty"`
	Color           string         `json:"color,omitempty"`
	Order           int            `json:"order,omitempty"`
	IsPublic        bool           `json:"isPublic,omitempty"`
}

// UpdateCategoryRequest represents a request to update a category
type UpdateCategoryRequest struct {
	Name            *string         `json:"name,omitempty"`
	Description     *string         `json:"description,omitempty"`
	ParentID        *string         `json:"parentId,omitempty"`
	DepartmentID    *string         `json:"departmentId,omitempty"`
	DefaultPriority *TicketPriority `json:"defaultPriority,omitempty"`
	Icon            *string         `json:"icon,omitempty"`
	Color           *string         `json:"color,omitempty"`
	Order           *int            `json:"order,omitempty"`
	IsPublic        *bool           `json:"isPublic,omitempty"`
	IsActive        *bool           `json:"isActive,omitempty"`
}

// CreateSLAPolicyRequest represents a request to create an SLA policy
type CreateSLAPolicyRequest struct {
	Name             string        `json:"name"`
	Description      string        `json:"description,omitempty"`
	IsDefault        bool          `json:"isDefault,omitempty"`
	Priorities       []SLAPriority `json:"priorities"`
	UseBusinessHours bool          `json:"useBusinessHours,omitempty"`
	BusinessHoursID  string        `json:"businessHoursId,omitempty"`
}

// UpdateSLAPolicyRequest represents a request to update an SLA policy
type UpdateSLAPolicyRequest struct {
	Name             *string       `json:"name,omitempty"`
	Description      *string       `json:"description,omitempty"`
	IsDefault        *bool         `json:"isDefault,omitempty"`
	Priorities       []SLAPriority `json:"priorities,omitempty"`
	UseBusinessHours *bool         `json:"useBusinessHours,omitempty"`
	BusinessHoursID  *string       `json:"businessHoursId,omitempty"`
	IsActive         *bool         `json:"isActive,omitempty"`
}

// CreateCannedResponseRequest represents a request to create a canned response
type CreateCannedResponseRequest struct {
	Title        string   `json:"title"`
	Content      string   `json:"content"`
	Shortcut     string   `json:"shortcut,omitempty"`
	Category     string   `json:"category,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	IsGlobal     bool     `json:"isGlobal,omitempty"`
	DepartmentID string   `json:"departmentId,omitempty"`
}

// UpdateCannedResponseRequest represents a request to update a canned response
type UpdateCannedResponseRequest struct {
	Title        *string  `json:"title,omitempty"`
	Content      *string  `json:"content,omitempty"`
	Shortcut     *string  `json:"shortcut,omitempty"`
	Category     *string  `json:"category,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	IsGlobal     *bool    `json:"isGlobal,omitempty"`
	DepartmentID *string  `json:"departmentId,omitempty"`
	IsActive     *bool    `json:"isActive,omitempty"`
}

// TicketFilter represents filters for listing tickets
type TicketFilter struct {
	Status       []TicketStatus   `json:"status,omitempty"`
	Priority     []TicketPriority `json:"priority,omitempty"`
	DepartmentID string           `json:"department_id,omitempty"`
	CategoryID   string           `json:"category_id,omitempty"`
	AssignedTo   string           `json:"assigned_to,omitempty"`
	Search       string           `json:"search,omitempty"`
	Page         int              `json:"page,omitempty"`
	PerPage      int              `json:"per_page,omitempty"`
}

// TicketListResponse represents a paginated list of tickets
type TicketListResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Items      []Ticket `json:"items"`
		Page       int      `json:"page"`
		PerPage    int      `json:"perPage"`
		TotalCount int64    `json:"totalCount"`
		HasMore    bool     `json:"hasMore"`
	} `json:"data"`
}
