package ticket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client is the ticket service SDK client
type Client struct {
	baseURL    string
	httpClient *http.Client
	token      string
	tenantID   string
	userID     string
}

// ClientConfig holds configuration for ticket client
type ClientConfig struct {
	BaseURL  string
	Token    string
	TenantID string
	UserID   string
	Timeout  time.Duration
}

// NewClient creates a new ticket service client
func NewClient(config ClientConfig) *Client {
	timeout := config.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &Client{
		baseURL: strings.TrimSuffix(config.BaseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
		token:    config.Token,
		tenantID: config.TenantID,
		userID:   config.UserID,
	}
}

// SetToken updates the authentication token
func (c *Client) SetToken(token string) {
	c.token = token
}

// SetTenantID updates the tenant ID
func (c *Client) SetTenantID(tenantID string) {
	c.tenantID = tenantID
}

// SetUserID updates the user ID
func (c *Client) SetUserID(userID string) {
	c.userID = userID
}

// doRequest performs an HTTP request with auth headers
func (c *Client) doRequest(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Response, error) {
	reqURL := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, reqURL, body)
	if err != nil {
		return nil, err
	}

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.tenantID != "" {
		req.Header.Set("X-Tenant-ID", c.tenantID)
	}
	if c.userID != "" {
		req.Header.Set("X-User-ID", c.userID)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return c.httpClient.Do(req)
}

// doJSON performs a JSON request and decodes the response
func (c *Client) doJSON(ctx context.Context, method, path string, reqBody, respBody interface{}) error {
	var body io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}
		body = bytes.NewReader(data)
	}

	resp, err := c.doRequest(ctx, method, path, body, "application/json")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return c.parseError(resp)
	}

	if respBody != nil {
		if err := json.NewDecoder(resp.Body).Decode(respBody); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// parseError parses an error response
func (c *Client) parseError(resp *http.Response) error {
	var errResp struct {
		Success bool `json:"success"`
		Error   struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
		return fmt.Errorf("request failed with status %d", resp.StatusCode)
	}
	if errResp.Error.Message != "" {
		return fmt.Errorf("%s: %s", errResp.Error.Code, errResp.Error.Message)
	}
	return fmt.Errorf("request failed with status %d", resp.StatusCode)
}

// ======================================
// Tickets
// ======================================

// CreateTicket creates a new ticket
func (c *Client) CreateTicket(ctx context.Context, req *CreateTicketRequest) (*Ticket, error) {
	var resp struct {
		Data Ticket `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/tickets", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetTicket gets a ticket by ID
func (c *Client) GetTicket(ctx context.Context, id string) (*Ticket, error) {
	var resp struct {
		Data Ticket `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/tickets/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetTicketByNumber gets a ticket by ticket number
func (c *Client) GetTicketByNumber(ctx context.Context, ticketNumber string) (*Ticket, error) {
	var resp struct {
		Data Ticket `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/tickets/number/%s", ticketNumber), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateTicket updates a ticket
func (c *Client) UpdateTicket(ctx context.Context, id string, req *UpdateTicketRequest) (*Ticket, error) {
	var resp struct {
		Data Ticket `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/tickets/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteTicket deletes a ticket
func (c *Client) DeleteTicket(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/tickets/%s", id), nil, nil)
}

// ListTickets lists tickets with filtering
func (c *Client) ListTickets(ctx context.Context, filter *TicketFilter) (*TicketListResponse, error) {
	query := c.buildTicketFilterQuery(filter)
	path := "/api/v1/tickets" + query

	var resp TicketListResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTicketStats gets ticket statistics
func (c *Client) GetTicketStats(ctx context.Context) (*TicketStats, error) {
	var resp struct {
		Data TicketStats `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/tickets/stats", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ChangeStatus changes ticket status
func (c *Client) ChangeStatus(ctx context.Context, id string, status TicketStatus, comment string) error {
	req := ChangeStatusRequest{Status: status, Comment: comment}
	return c.doJSON(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/tickets/%s/status", id), req, nil)
}

// RateTicket rates a resolved ticket
func (c *Client) RateTicket(ctx context.Context, id string, rating int, comment string) error {
	req := RateTicketRequest{Rating: rating, Comment: comment}
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/tickets/%s/rate", id), req, nil)
}

// GetTicketMessages gets ticket messages
func (c *Client) GetTicketMessages(ctx context.Context, id string) ([]TicketMessage, error) {
	var resp struct {
		Data []TicketMessage `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/tickets/%s/messages", id), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// AddMessage adds a message to ticket
func (c *Client) AddMessage(ctx context.Context, id string, req *CreateMessageRequest) (*TicketMessage, error) {
	var resp struct {
		Data TicketMessage `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/tickets/%s/messages", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetTicketHistory gets ticket history
func (c *Client) GetTicketHistory(ctx context.Context, id string) ([]TicketHistory, error) {
	var resp struct {
		Data []TicketHistory `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/tickets/%s/history", id), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetCustomerTickets gets tickets for a customer
func (c *Client) GetCustomerTickets(ctx context.Context, customerID string) ([]Ticket, error) {
	var resp struct {
		Data []Ticket `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/tickets/customer/%s", customerID), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// ======================================
// Agent Operations
// ======================================

// AssignTicket assigns a ticket to an agent
func (c *Client) AssignTicket(ctx context.Context, id, assigneeID, comment string) error {
	req := AssignTicketRequest{AssigneeID: assigneeID, Comment: comment}
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/tickets/%s/assign", id), req, nil)
}

// TransferTicket transfers a ticket to another department
func (c *Client) TransferTicket(ctx context.Context, id string, req *TransferTicketRequest) error {
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/tickets/%s/transfer", id), req, nil)
}

// GetAgentTickets gets tickets assigned to an agent
func (c *Client) GetAgentTickets(ctx context.Context, agentID string) ([]Ticket, error) {
	var resp struct {
		Data []Ticket `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/agent/tickets/%s", agentID), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// ======================================
// Departments (Public)
// ======================================

// ListDepartments lists all departments
func (c *Client) ListDepartments(ctx context.Context) ([]Department, error) {
	var resp struct {
		Data []Department `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/departments", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetDepartment gets a department by ID
func (c *Client) GetDepartment(ctx context.Context, id string) (*Department, error) {
	var resp struct {
		Data Department `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/departments/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ======================================
// Categories (Public)
// ======================================

// ListCategories lists all categories
func (c *Client) ListCategories(ctx context.Context) ([]Category, error) {
	var resp struct {
		Data []Category `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/categories", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetCategory gets a category by ID
func (c *Client) GetCategory(ctx context.Context, id string) (*Category, error) {
	var resp struct {
		Data Category `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/categories/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ======================================
// Admin - Agents
// ======================================

// CreateAgent creates an agent
func (c *Client) CreateAgent(ctx context.Context, req *CreateAgentRequest) (*Agent, error) {
	var resp struct {
		Data Agent `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/admin/agents", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListAgents lists all agents
func (c *Client) ListAgents(ctx context.Context) ([]Agent, error) {
	var resp struct {
		Data []Agent `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/admin/agents", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetAgent gets an agent by ID
func (c *Client) GetAgent(ctx context.Context, id string) (*Agent, error) {
	var resp struct {
		Data Agent `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/admin/agents/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateAgent updates an agent
func (c *Client) UpdateAgent(ctx context.Context, id string, req *UpdateAgentRequest) (*Agent, error) {
	var resp struct {
		Data Agent `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/admin/agents/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteAgent deletes an agent
func (c *Client) DeleteAgent(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/admin/agents/%s", id), nil, nil)
}

// UpdateAgentStatus updates an agent's status
func (c *Client) UpdateAgentStatus(ctx context.Context, id string, status AgentStatus) error {
	req := struct {
		Status AgentStatus `json:"status"`
	}{Status: status}
	return c.doJSON(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/admin/agents/%s/status", id), req, nil)
}

// ======================================
// Admin - Departments
// ======================================

// CreateDepartment creates a department
func (c *Client) CreateDepartment(ctx context.Context, req *CreateDepartmentRequest) (*Department, error) {
	var resp struct {
		Data Department `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/admin/departments", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateDepartment updates a department
func (c *Client) UpdateDepartment(ctx context.Context, id string, req *UpdateDepartmentRequest) (*Department, error) {
	var resp struct {
		Data Department `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/admin/departments/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteDepartment deletes a department
func (c *Client) DeleteDepartment(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/admin/departments/%s", id), nil, nil)
}

// GetDepartmentAgents gets agents in a department
func (c *Client) GetDepartmentAgents(ctx context.Context, id string) ([]Agent, error) {
	var resp struct {
		Data []Agent `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/admin/departments/%s/agents", id), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// AddAgentToDepartment adds an agent to a department
func (c *Client) AddAgentToDepartment(ctx context.Context, departmentID, agentID string) error {
	return c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/api/v1/admin/departments/%s/agents/%s", departmentID, agentID), nil, nil)
}

// RemoveAgentFromDepartment removes an agent from a department
func (c *Client) RemoveAgentFromDepartment(ctx context.Context, departmentID, agentID string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/admin/departments/%s/agents/%s", departmentID, agentID), nil, nil)
}

// ======================================
// Admin - Categories
// ======================================

// CreateCategory creates a category
func (c *Client) CreateCategory(ctx context.Context, req *CreateCategoryRequest) (*Category, error) {
	var resp struct {
		Data Category `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/admin/categories", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateCategory updates a category
func (c *Client) UpdateCategory(ctx context.Context, id string, req *UpdateCategoryRequest) (*Category, error) {
	var resp struct {
		Data Category `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/admin/categories/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteCategory deletes a category
func (c *Client) DeleteCategory(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/admin/categories/%s", id), nil, nil)
}

// ======================================
// Admin - SLA Policies
// ======================================

// CreateSLAPolicy creates an SLA policy
func (c *Client) CreateSLAPolicy(ctx context.Context, req *CreateSLAPolicyRequest) (*SLAPolicy, error) {
	var resp struct {
		Data SLAPolicy `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/admin/sla-policies", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListSLAPolicies lists all SLA policies
func (c *Client) ListSLAPolicies(ctx context.Context) ([]SLAPolicy, error) {
	var resp struct {
		Data []SLAPolicy `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/admin/sla-policies", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetSLAPolicy gets an SLA policy by ID
func (c *Client) GetSLAPolicy(ctx context.Context, id string) (*SLAPolicy, error) {
	var resp struct {
		Data SLAPolicy `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/admin/sla-policies/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateSLAPolicy updates an SLA policy
func (c *Client) UpdateSLAPolicy(ctx context.Context, id string, req *UpdateSLAPolicyRequest) (*SLAPolicy, error) {
	var resp struct {
		Data SLAPolicy `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/admin/sla-policies/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteSLAPolicy deletes an SLA policy
func (c *Client) DeleteSLAPolicy(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/admin/sla-policies/%s", id), nil, nil)
}

// ======================================
// Admin - Canned Responses
// ======================================

// CreateCannedResponse creates a canned response
func (c *Client) CreateCannedResponse(ctx context.Context, req *CreateCannedResponseRequest) (*CannedResponse, error) {
	var resp struct {
		Data CannedResponse `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/admin/canned-responses", req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListCannedResponses lists all canned responses
func (c *Client) ListCannedResponses(ctx context.Context) ([]CannedResponse, error) {
	var resp struct {
		Data []CannedResponse `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/admin/canned-responses", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetCannedResponse gets a canned response by ID
func (c *Client) GetCannedResponse(ctx context.Context, id string) (*CannedResponse, error) {
	var resp struct {
		Data CannedResponse `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/v1/admin/canned-responses/%s", id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// UpdateCannedResponse updates a canned response
func (c *Client) UpdateCannedResponse(ctx context.Context, id string, req *UpdateCannedResponseRequest) (*CannedResponse, error) {
	var resp struct {
		Data CannedResponse `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/admin/canned-responses/%s", id), req, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// DeleteCannedResponse deletes a canned response
func (c *Client) DeleteCannedResponse(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/admin/canned-responses/%s", id), nil, nil)
}

// ======================================
// Admin - Bulk Operations
// ======================================

// BulkAssign assigns multiple tickets to an agent
func (c *Client) BulkAssign(ctx context.Context, ticketIDs []string, agentID string) error {
	req := struct {
		TicketIDs []string `json:"ticketIds"`
		AgentID   string   `json:"agentId"`
	}{TicketIDs: ticketIDs, AgentID: agentID}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/admin/bulk/assign", req, nil)
}

// BulkChangeStatus changes status of multiple tickets
func (c *Client) BulkChangeStatus(ctx context.Context, ticketIDs []string, status TicketStatus) error {
	req := struct {
		TicketIDs []string     `json:"ticketIds"`
		Status    TicketStatus `json:"status"`
	}{TicketIDs: ticketIDs, Status: status}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/admin/bulk/status", req, nil)
}

// BulkChangePriority changes priority of multiple tickets
func (c *Client) BulkChangePriority(ctx context.Context, ticketIDs []string, priority TicketPriority) error {
	req := struct {
		TicketIDs []string       `json:"ticketIds"`
		Priority  TicketPriority `json:"priority"`
	}{TicketIDs: ticketIDs, Priority: priority}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/admin/bulk/priority", req, nil)
}

// BulkTransfer transfers multiple tickets to a department
func (c *Client) BulkTransfer(ctx context.Context, ticketIDs []string, departmentID string) error {
	req := struct {
		TicketIDs    []string `json:"ticketIds"`
		DepartmentID string   `json:"departmentId"`
	}{TicketIDs: ticketIDs, DepartmentID: departmentID}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/admin/bulk/transfer", req, nil)
}

// BulkDelete deletes multiple tickets
func (c *Client) BulkDelete(ctx context.Context, ticketIDs []string) error {
	req := struct {
		TicketIDs []string `json:"ticketIds"`
	}{TicketIDs: ticketIDs}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/admin/bulk/delete", req, nil)
}

// ======================================
// Admin - Dashboard
// ======================================

// GetDashboard gets dashboard statistics
func (c *Client) GetDashboard(ctx context.Context) (*DashboardStats, error) {
	var resp struct {
		Data DashboardStats `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/admin/dashboard", nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetSLABreached gets SLA breached tickets
func (c *Client) GetSLABreached(ctx context.Context) ([]Ticket, error) {
	var resp struct {
		Data []Ticket `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/admin/dashboard/sla-breached", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetDueSoon gets tickets due soon
func (c *Client) GetDueSoon(ctx context.Context) ([]Ticket, error) {
	var resp struct {
		Data []Ticket `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/admin/dashboard/due-soon", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetUnassigned gets unassigned tickets
func (c *Client) GetUnassigned(ctx context.Context) ([]Ticket, error) {
	var resp struct {
		Data []Ticket `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/admin/dashboard/unassigned", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// ======================================
// Health
// ======================================

// Health checks the service health
func (c *Client) Health(ctx context.Context) error {
	resp, err := c.doRequest(ctx, http.MethodGet, "/health", nil, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed with status %d", resp.StatusCode)
	}
	return nil
}

// ======================================
// Helpers
// ======================================

func (c *Client) buildTicketFilterQuery(filter *TicketFilter) string {
	if filter == nil {
		return ""
	}

	params := url.Values{}
	if len(filter.Status) > 0 {
		statuses := make([]string, len(filter.Status))
		for i, s := range filter.Status {
			statuses[i] = string(s)
		}
		params.Set("status", strings.Join(statuses, ","))
	}
	if len(filter.Priority) > 0 {
		priorities := make([]string, len(filter.Priority))
		for i, p := range filter.Priority {
			priorities[i] = string(p)
		}
		params.Set("priority", strings.Join(priorities, ","))
	}
	if filter.DepartmentID != "" {
		params.Set("department_id", filter.DepartmentID)
	}
	if filter.CategoryID != "" {
		params.Set("category_id", filter.CategoryID)
	}
	if filter.AssignedTo != "" {
		params.Set("assigned_to", filter.AssignedTo)
	}
	if filter.Search != "" {
		params.Set("search", filter.Search)
	}
	if filter.Page > 0 {
		params.Set("page", fmt.Sprintf("%d", filter.Page))
	}
	if filter.PerPage > 0 {
		params.Set("per_page", fmt.Sprintf("%d", filter.PerPage))
	}

	if len(params) == 0 {
		return ""
	}
	return "?" + params.Encode()
}
