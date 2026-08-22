package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Client is the storage service client
type Client struct {
	baseURL         string
	httpClient      *http.Client
	token           string
	tenantID        string
	applicationCode string
	language        string
}

// ClientConfig holds configuration for storage client
type ClientConfig struct {
	BaseURL         string
	Token           string
	TenantID        string
	ApplicationCode string
	Language        string
	Timeout         time.Duration
}

// NewClient creates a new storage client
func NewClient(config ClientConfig) *Client {
	timeout := config.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	appCode := config.ApplicationCode
	if appCode == "" {
		appCode = "storage"
	}

	return &Client{
		baseURL: strings.TrimSuffix(config.BaseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
		token:           config.Token,
		tenantID:        config.TenantID,
		applicationCode: appCode,
		language:        config.Language,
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

// SetApplicationCode updates the application code header
func (c *Client) SetApplicationCode(code string) {
	c.applicationCode = code
}

// SetLanguage updates the language header
func (c *Client) SetLanguage(lang string) {
	c.language = lang
}

// RequestID is a context key for passing request ID
type contextKey string

const (
	requestIDKey     contextKey = "x-request-id"
	correlationIDKey contextKey = "x-correlation-id"
	idempotencyKey   contextKey = "idempotency-key"
)

// doRequest performs an HTTP request with all required headers
func (c *Client) doRequest(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Response, error) {
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}

	// Auth headers
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	// Tenant + application headers
	if c.tenantID != "" {
		req.Header.Set("X-Tenant-Id", c.tenantID)
	}
	if c.applicationCode != "" {
		req.Header.Set("X-Application-Code", c.applicationCode)
	}

	// Language headers
	if c.language != "" {
		req.Header.Set("X-Language", c.language)
		req.Header.Set("Accept-Language", c.language)
	}

	// Request/Correlation ID from context
	if reqID, ok := ctx.Value(requestIDKey).(string); ok && reqID != "" {
		req.Header.Set("X-Request-Id", reqID)
	}
	if corrID, ok := ctx.Value(correlationIDKey).(string); ok && corrID != "" {
		req.Header.Set("X-Correlation-Id", corrID)
	}

	// Idempotency key from context
	if idemKey, ok := ctx.Value(idempotencyKey).(string); ok && idemKey != "" {
		req.Header.Set("Idempotency-Key", idemKey)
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

// parseError extracts error message from response
func (c *Client) parseError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	var errResp struct {
		Success    bool   `json:"success"`
		ResultCode int    `json:"resultCode"`
		Message    string `json:"message"`
		Error      string `json:"error"`
	}
	if err := json.Unmarshal(body, &errResp); err == nil {
		if errResp.Error != "" {
			return fmt.Errorf("%s", errResp.Error)
		}
		if errResp.Message != "" {
			return fmt.Errorf("%s", errResp.Message)
		}
	}
	return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
}

// UploadOptions holds optional parameters for file upload
type UploadOptions struct {
	FolderID   *uuid.UUID
	Category   string
	EntityType string
	EntityID   *uuid.UUID
	Visibility  string
	Metadata   map[string]string
}

// ListFilesFilter holds filter parameters for listing files
type ListFilesFilter struct {
	FolderID        *uuid.UUID
	ApplicationCode string
	Name            string
	MimeType        string
	FileType        string
	Category        string
	EntityType      string
	EntityID        *uuid.UUID
	Visibility       string
	Status          string
	OwnerUserID     *uuid.UUID
	UploadedBy      *uuid.UUID
	Tags            []string
	Page            int
	PageSize        int
	SortBy          string
	SortOrder       string
}
type FileInfo struct {
	ID              uuid.UUID              `json:"id"`
	TenantID        uuid.UUID              `json:"tenant_id"`
	ApplicationCode string                 `json:"application_code"`
	FolderID        *uuid.UUID             `json:"folder_id,omitempty"`
	Name            string                 `json:"name"`
	OriginalName    string                 `json:"original_name"`
	Path            string                 `json:"path"`
	MimeType        string                 `json:"mime_type"`
	Extension       string                 `json:"extension,omitempty"`
	FileType        string                 `json:"file_type"`
	Size            int64                  `json:"size"`
	SizeFormatted   string                 `json:"size_formatted"`
	Hash            string                 `json:"hash"`
	StorageProvider string                 `json:"storage_provider"`
	StorageKey      string                 `json:"storage_key"`
	Visibility      string                 `json:"visibility"`
	Category        string                 `json:"category,omitempty"`
	EntityType      string                 `json:"entity_type,omitempty"`
	EntityID        *uuid.UUID             `json:"entity_id,omitempty"`
	Status          string                 `json:"status"`
	OwnerUserID     *uuid.UUID             `json:"owner_user_id,omitempty"`
	IsPublic        bool                   `json:"is_public"`
	Version         int                    `json:"version_number"`
	Downloads       int                    `json:"downloads"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
	Tags            []string               `json:"tags,omitempty"`
	UploadedBy      uuid.UUID              `json:"uploaded_by"`
	CreatedByUserID *uuid.UUID             `json:"created_by_user_id,omitempty"`
	URL             string                 `json:"url,omitempty"`
	ThumbnailURL    string                 `json:"thumbnail_url,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

// FolderInfo represents folder metadata
type FolderInfo struct {
	ID          uuid.UUID    `json:"id"`
	TenantID    uuid.UUID    `json:"tenant_id"`
	ParentID    *uuid.UUID   `json:"parent_id,omitempty"`
	Name        string       `json:"name"`
	Path        string       `json:"path"`
	Description string       `json:"description"`
	CreatedBy   uuid.UUID    `json:"created_by"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	Children    []FolderInfo `json:"children,omitempty"`
	FileCount   int          `json:"file_count,omitempty"`
	FolderCount int          `json:"folder_count,omitempty"`
}

// ShareInfo represents a file share
type ShareInfo struct {
	ID            uuid.UUID  `json:"id"`
	FileID        uuid.UUID  `json:"file_id"`
	Token         string     `json:"token"`
	ShareURL      string     `json:"share_url"`
	HasPassword   bool       `json:"has_password"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	MaxDownloads  *int       `json:"max_downloads,omitempty"`
	DownloadCount int        `json:"download_count"`
	AllowPreview  bool       `json:"allow_preview"`
	IsActive      bool       `json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
}

// UploadSession represents a chunked upload session
type UploadSession struct {
	ID             uuid.UUID  `json:"id"`
	FileName       string     `json:"file_name"`
	MimeType       string     `json:"mime_type"`
	TotalSize      int64      `json:"total_size"`
	ChunkSize      int64      `json:"chunk_size"`
	TotalChunks    int        `json:"total_chunks"`
	UploadedChunks []int      `json:"uploaded_chunks"`
	Progress       float64    `json:"progress"`
	Status         string     `json:"status"`
	ExpiresAt      time.Time  `json:"expires_at"`
	FolderID       *uuid.UUID `json:"folder_id,omitempty"`
}

// StorageUsage represents storage usage statistics
type StorageUsage struct {
	TenantID       uuid.UUID `json:"tenant_id"`
	TotalBytes     int64     `json:"total_bytes"`
	TotalFiles     int       `json:"total_files"`
	TotalFolders   int       `json:"total_folders"`
	QuotaBytes     int64     `json:"quota_bytes"`
	TotalFormatted string    `json:"total_formatted"`
	QuotaFormatted string    `json:"quota_formatted"`
	UsagePercent   float64   `json:"usage_percent"`
}

// ImageTransformOptions for image processing
type ImageTransformOptions struct {
	Width     int
	Height    int
	Quality   int
	Format    string // jpeg, png, webp, avif
	Fit       string // contain, cover, fill
	Blur      int
	Sharpen   bool
	Grayscale bool
	Rotate    int // 90, 180, 270
}

// Paginated results
// Matches the storage backend envelope: result.data holds the items.
type PaginatedResult[T any] struct {
	Data       []T `json:"data"`
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalPages int `json:"total_pages"`
}

// apiResponse matches go-common BaseHttpResponse envelope.
type apiResponse[T any] struct {
	Result     T      `json:"result"`
	Success    bool   `json:"success"`
	ResultCode int    `json:"resultCode"`
	Message    string `json:"message,omitempty"`
	Error      any    `json:"error,omitempty"`
}

// File Operations

// Upload uploads a file from a reader
func (c *Client) Upload(ctx context.Context, filename string, reader io.Reader, folderID *uuid.UUID) (*FileInfo, error) {
	return c.UploadWithOptions(ctx, filename, reader, UploadOptions{FolderID: folderID})
}

// UploadWithOptions uploads a file with category, visibility, entity context
func (c *Client) UploadWithOptions(ctx context.Context, filename string, reader io.Reader, opts UploadOptions) (*FileInfo, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	if _, err := io.Copy(part, reader); err != nil {
		return nil, fmt.Errorf("failed to copy file content: %w", err)
	}

	if opts.FolderID != nil {
		_ = writer.WriteField("folder_id", opts.FolderID.String())
	}
	if opts.Category != "" {
		_ = writer.WriteField("category", opts.Category)
	}
	if opts.EntityType != "" {
		_ = writer.WriteField("entity_type", opts.EntityType)
	}
	if opts.EntityID != nil {
		_ = writer.WriteField("entity_id", opts.EntityID.String())
	}
	if opts.Visibility != "" {
		_ = writer.WriteField("visibility", opts.Visibility)
	}

	writer.Close()

	resp, err := c.doRequest(ctx, "POST", "/api/v1/files", body, writer.FormDataContentType())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, c.parseError(resp)
	}

	var result apiResponse[FileInfo]
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result.Result, nil
}

// UploadFile uploads a file from path
func (c *Client) UploadFile(ctx context.Context, filePath string, folderID *uuid.UUID) (*FileInfo, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return c.Upload(ctx, filepath.Base(filePath), file, folderID)
}

// UploadBytes uploads file content from bytes
func (c *Client) UploadBytes(ctx context.Context, filename string, data []byte, folderID *uuid.UUID) (*FileInfo, error) {
	return c.Upload(ctx, filename, bytes.NewReader(data), folderID)
}

// Get retrieves file metadata
func (c *Client) Get(ctx context.Context, fileID uuid.UUID) (*FileInfo, error) {
	var result apiResponse[FileInfo]
	if err := c.doJSON(ctx, "GET", "/api/v1/files/"+fileID.String(), nil, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// Download downloads a file
func (c *Client) Download(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, string, error) {
	resp, err := c.doRequest(ctx, "GET", "/api/v1/files/"+fileID.String()+"/download", nil, "")
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, "", fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	return resp.Body, resp.Header.Get("Content-Type"), nil
}

// DownloadWithTransform downloads a file with image transformations
func (c *Client) DownloadWithTransform(ctx context.Context, fileID uuid.UUID, opts ImageTransformOptions) (io.ReadCloser, string, error) {
	path := "/api/v1/files/" + fileID.String() + "/download"

	var params []string
	if opts.Width > 0 {
		params = append(params, fmt.Sprintf("w=%d", opts.Width))
	}
	if opts.Height > 0 {
		params = append(params, fmt.Sprintf("h=%d", opts.Height))
	}
	if opts.Quality > 0 {
		params = append(params, fmt.Sprintf("q=%d", opts.Quality))
	}
	if opts.Format != "" {
		params = append(params, "f="+opts.Format)
	}
	if opts.Fit != "" {
		params = append(params, "fit="+opts.Fit)
	}
	if opts.Blur > 0 {
		params = append(params, fmt.Sprintf("blur=%d", opts.Blur))
	}
	if opts.Sharpen {
		params = append(params, "sharpen=true")
	}
	if opts.Grayscale {
		params = append(params, "grayscale=true")
	}
	if opts.Rotate != 0 {
		params = append(params, fmt.Sprintf("rotate=%d", opts.Rotate))
	}

	if len(params) > 0 {
		path += "?" + strings.Join(params, "&")
	}

	resp, err := c.doRequest(ctx, "GET", path, nil, "")
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, "", fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	return resp.Body, resp.Header.Get("Content-Type"), nil
}

// DownloadThumbnail downloads a file thumbnail
func (c *Client) DownloadThumbnail(ctx context.Context, fileID uuid.UUID, size int) (io.ReadCloser, string, error) {
	path := fmt.Sprintf("/api/v1/files/%s/thumbnail?size=%d", fileID.String(), size)

	resp, err := c.doRequest(ctx, "GET", path, nil, "")
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, "", fmt.Errorf("thumbnail download failed")
	}

	return resp.Body, resp.Header.Get("Content-Type"), nil
}

// GetURL gets a signed URL for a file
func (c *Client) GetURL(ctx context.Context, fileID uuid.UUID, expiresIn int) (string, error) {
	path := fmt.Sprintf("/api/v1/files/%s/url?expires=%d", fileID.String(), expiresIn)
	var result apiResponse[struct {
		URL string `json:"url"`
	}]
	if err := c.doJSON(ctx, "GET", path, nil, &result); err != nil {
		return "", err
	}
	return result.Result.URL, nil
}

// Update updates file metadata
func (c *Client) Update(ctx context.Context, fileID uuid.UUID, updates map[string]interface{}) (*FileInfo, error) {
	var result apiResponse[FileInfo]
	if err := c.doJSON(ctx, "PATCH", "/api/v1/files/"+fileID.String(), updates, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// Delete deletes a file
func (c *Client) Delete(ctx context.Context, fileID uuid.UUID) error {
	resp, err := c.doRequest(ctx, "DELETE", "/api/v1/files/"+fileID.String(), nil, "")
	if err != nil {
		return err
	}
	resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("delete failed with status: %d", resp.StatusCode)
	}
	return nil
}

// ListFiles lists files with optional filters
func (c *Client) ListFiles(ctx context.Context, folderID *uuid.UUID, page, pageSize int) (*PaginatedResult[FileInfo], error) {
	return c.ListFilesWithFilters(ctx, ListFilesFilter{
		FolderID: folderID,
		Page:     page,
		PageSize: pageSize,
	})
}

// ListFilesWithFilters lists files with comprehensive filters
func (c *Client) ListFilesWithFilters(ctx context.Context, filter ListFilesFilter) (*PaginatedResult[FileInfo], error) {
	path := "/api/v1/files"
	var params []string

	if filter.FolderID != nil {
		params = append(params, "folder_id="+filter.FolderID.String())
	}
	if filter.Name != "" {
		params = append(params, "name="+filter.Name)
	}
	if filter.MimeType != "" {
		params = append(params, "mime_type="+filter.MimeType)
	}
	if filter.FileType != "" {
		params = append(params, "file_type="+filter.FileType)
	}
	if filter.Category != "" {
		params = append(params, "category="+filter.Category)
	}
	if filter.EntityType != "" {
		params = append(params, "entity_type="+filter.EntityType)
	}
	if filter.EntityID != nil {
		params = append(params, "entity_id="+filter.EntityID.String())
	}
	if filter.Visibility != "" {
		params = append(params, "visibility="+filter.Visibility)
	}
	if filter.Status != "" {
		params = append(params, "status="+filter.Status)
	}
	if filter.ApplicationCode != "" {
		params = append(params, "application_code="+filter.ApplicationCode)
	}
	if filter.Page > 0 {
		params = append(params, fmt.Sprintf("page=%d", filter.Page))
	}
	if filter.PageSize > 0 {
		params = append(params, fmt.Sprintf("page_size=%d", filter.PageSize))
	}
	if filter.SortBy != "" {
		params = append(params, "sort_by="+filter.SortBy)
	}
	if filter.SortOrder != "" {
		params = append(params, "sort_order="+filter.SortOrder)
	}

	if len(params) > 0 {
		path += "?" + strings.Join(params, "&")
	}

	var result apiResponse[PaginatedResult[FileInfo]]
	if err := c.doJSON(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// CopyFile copies a file
func (c *Client) CopyFile(ctx context.Context, fileID uuid.UUID, name string, folderID *uuid.UUID) (*FileInfo, error) {
	body := map[string]interface{}{"name": name}
	if folderID != nil {
		body["folder_id"] = folderID.String()
	}

	var result apiResponse[FileInfo]
	if err := c.doJSON(ctx, "POST", "/api/v1/files/"+fileID.String()+"/copy", body, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// Folder Operations

// CreateFolder creates a new folder
func (c *Client) CreateFolder(ctx context.Context, name, description string, parentID *uuid.UUID) (*FolderInfo, error) {
	body := map[string]interface{}{
		"name":        name,
		"description": description,
	}
	if parentID != nil {
		body["parent_id"] = parentID.String()
	}

	var result apiResponse[FolderInfo]
	if err := c.doJSON(ctx, "POST", "/api/v1/folders", body, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// GetFolder retrieves folder metadata
func (c *Client) GetFolder(ctx context.Context, folderID uuid.UUID) (*FolderInfo, error) {
	var result apiResponse[FolderInfo]
	if err := c.doJSON(ctx, "GET", "/api/v1/folders/"+folderID.String(), nil, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// UpdateFolder updates folder metadata
func (c *Client) UpdateFolder(ctx context.Context, folderID uuid.UUID, updates map[string]interface{}) (*FolderInfo, error) {
	var result apiResponse[FolderInfo]
	if err := c.doJSON(ctx, "PATCH", "/api/v1/folders/"+folderID.String(), updates, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// DeleteFolder deletes a folder and its contents
func (c *Client) DeleteFolder(ctx context.Context, folderID uuid.UUID) error {
	resp, err := c.doRequest(ctx, "DELETE", "/api/v1/folders/"+folderID.String(), nil, "")
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("delete failed with status: %d", resp.StatusCode)
	}
	return nil
}

// ListFolders lists folders
func (c *Client) ListFolders(ctx context.Context, parentID *uuid.UUID, page, pageSize int) (*PaginatedResult[FolderInfo], error) {
	path := "/api/v1/folders"
	var params []string
	if parentID != nil {
		params = append(params, "parent_id="+parentID.String())
	}
	if page > 0 {
		params = append(params, fmt.Sprintf("page=%d", page))
	}
	if pageSize > 0 {
		params = append(params, fmt.Sprintf("page_size=%d", pageSize))
	}
	if len(params) > 0 {
		path += "?" + strings.Join(params, "&")
	}

	var result apiResponse[PaginatedResult[FolderInfo]]
	if err := c.doJSON(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// GetFolderTree gets folder tree structure
func (c *Client) GetFolderTree(ctx context.Context, parentID *uuid.UUID, depth int) ([]FolderInfo, error) {
	path := "/api/v1/folders/tree"
	var params []string
	if parentID != nil {
		params = append(params, "parent_id="+parentID.String())
	}
	if depth != 0 {
		params = append(params, fmt.Sprintf("depth=%d", depth))
	}
	if len(params) > 0 {
		path += "?" + strings.Join(params, "&")
	}

	var result apiResponse[[]FolderInfo]
	if err := c.doJSON(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return result.Result, nil
}

// GetFolderContents gets folder contents (files and subfolders)
func (c *Client) GetFolderContents(ctx context.Context, folderID *uuid.UUID) (*FolderContents, error) {
	path := "/api/v1/folders/root/contents"
	if folderID != nil {
		path = "/api/v1/folders/" + folderID.String() + "/contents"
	}

	var result apiResponse[FolderContents]
	if err := c.doJSON(ctx, "GET", path, nil, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// FolderContents represents folder contents response
type FolderContents struct {
	Folder     *FolderInfo  `json:"folder"`
	Subfolders []FolderInfo `json:"subfolders"`
	Files      []FileInfo   `json:"files"`
	Stats      struct {
		FileCount   int   `json:"file_count"`
		FolderCount int   `json:"folder_count"`
		TotalSize   int64 `json:"total_size"`
	} `json:"stats"`
}

// MoveFolder moves a folder to a new parent
func (c *Client) MoveFolder(ctx context.Context, folderID uuid.UUID, newParentID *uuid.UUID) (*FolderInfo, error) {
	body := map[string]interface{}{}
	if newParentID != nil {
		body["parent_id"] = newParentID.String()
	}

	var result apiResponse[FolderInfo]
	if err := c.doJSON(ctx, "POST", "/api/v1/folders/"+folderID.String()+"/move", body, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// Share Operations

// CreateShareOptions for creating a share
type CreateShareOptions struct {
	Password     string
	ExpiresAt    *time.Time
	MaxDownloads *int
	AllowPreview bool
}

// CreateShare creates a share link for a file
func (c *Client) CreateShare(ctx context.Context, fileID uuid.UUID, opts CreateShareOptions) (*ShareInfo, error) {
	body := map[string]interface{}{
		"file_id":       fileID.String(),
		"allow_preview": opts.AllowPreview,
	}
	if opts.Password != "" {
		body["password"] = opts.Password
	}
	if opts.ExpiresAt != nil {
		body["expires_at"] = opts.ExpiresAt.Format(time.RFC3339)
	}
	if opts.MaxDownloads != nil {
		body["max_downloads"] = *opts.MaxDownloads
	}

	var result apiResponse[ShareInfo]
	if err := c.doJSON(ctx, "POST", "/api/v1/shares", body, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// GetShare gets share details
func (c *Client) GetShare(ctx context.Context, shareID uuid.UUID) (*ShareInfo, error) {
	var result apiResponse[ShareInfo]
	if err := c.doJSON(ctx, "GET", "/api/v1/shares/"+shareID.String(), nil, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// GetFileShares gets all shares for a file
func (c *Client) GetFileShares(ctx context.Context, fileID uuid.UUID) ([]ShareInfo, error) {
	var result apiResponse[[]ShareInfo]
	if err := c.doJSON(ctx, "GET", "/api/v1/files/"+fileID.String()+"/shares", nil, &result); err != nil {
		return nil, err
	}
	return result.Result, nil
}

// DeleteShare deletes a share
func (c *Client) DeleteShare(ctx context.Context, shareID uuid.UUID) error {
	resp, err := c.doRequest(ctx, "DELETE", "/api/v1/shares/"+shareID.String(), nil, "")
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("delete failed")
	}
	return nil
}

// DeactivateShare deactivates a share without deleting it
func (c *Client) DeactivateShare(ctx context.Context, shareID uuid.UUID) error {
	resp, err := c.doRequest(ctx, "POST", "/api/v1/shares/"+shareID.String()+"/deactivate", nil, "")
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("deactivate failed")
	}
	return nil
}

// AccessPublicShare accesses a public share (no auth required)
func (c *Client) AccessPublicShare(ctx context.Context, token string) (*PublicShareInfo, error) {
	resp, err := http.Get(c.baseURL + "/share/" + token)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("share not found or expired")
	}

	var result apiResponse[PublicShareInfo]
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// PublicShareInfo represents public share info
type PublicShareInfo struct {
	FileName     string     `json:"file_name"`
	HasPassword  bool       `json:"has_password"`
	AllowPreview bool       `json:"allow_preview"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
}

// DownloadPublicShare downloads a shared file (no auth required)
func (c *Client) DownloadPublicShare(ctx context.Context, token, password string) (io.ReadCloser, string, error) {
	url := c.baseURL + "/share/" + token + "/download"
	if password != "" {
		url += "?password=" + password
	}

	resp, err := http.Get(url)
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, "", fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	return resp.Body, resp.Header.Get("Content-Type"), nil
}

// Chunked Upload Operations

// CreateUploadSession creates a new chunked upload session
func (c *Client) CreateUploadSession(ctx context.Context, fileName, mimeType string, totalSize int64, folderID *uuid.UUID) (*UploadSession, error) {
	body := map[string]interface{}{
		"file_name":  fileName,
		"mime_type":  mimeType,
		"total_size": totalSize,
	}
	if folderID != nil {
		body["folder_id"] = folderID.String()
	}

	var result apiResponse[UploadSession]
	if err := c.doJSON(ctx, "POST", "/api/v1/uploads", body, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// GetUploadSession gets upload session status
func (c *Client) GetUploadSession(ctx context.Context, sessionID uuid.UUID) (*UploadSession, error) {
	var result apiResponse[UploadSession]
	if err := c.doJSON(ctx, "GET", "/api/v1/uploads/"+sessionID.String(), nil, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// UploadChunk uploads a single chunk
func (c *Client) UploadChunk(ctx context.Context, sessionID uuid.UUID, chunkIndex int, data []byte) (*UploadSession, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("chunk_index", fmt.Sprintf("%d", chunkIndex))

	part, err := writer.CreateFormFile("chunk", "chunk")
	if err != nil {
		return nil, err
	}
	part.Write(data)
	writer.Close()

	path := "/api/v1/uploads/" + sessionID.String() + "/chunks"
	resp, err := c.doRequest(ctx, "POST", path, body, writer.FormDataContentType())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, c.parseError(resp)
	}

	var result apiResponse[UploadSession]
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// CompleteUpload completes a chunked upload
func (c *Client) CompleteUpload(ctx context.Context, sessionID uuid.UUID) error {
	resp, err := c.doRequest(ctx, "POST", "/api/v1/uploads/"+sessionID.String()+"/complete", nil, "")
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("complete failed")
	}
	return nil
}

// CancelUpload cancels a chunked upload
func (c *Client) CancelUpload(ctx context.Context, sessionID uuid.UUID) error {
	resp, err := c.doRequest(ctx, "DELETE", "/api/v1/uploads/"+sessionID.String(), nil, "")
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// UploadLargeFile uploads a large file using chunked upload with progress
func (c *Client) UploadLargeFile(ctx context.Context, fileName, mimeType string, reader io.Reader, totalSize, chunkSize int64, folderID *uuid.UUID, progress func(uploaded, total int64)) (*UploadSession, error) {
	session, err := c.CreateUploadSession(ctx, fileName, mimeType, totalSize, folderID)
	if err != nil {
		return nil, err
	}

	buf := make([]byte, chunkSize)
	var uploaded int64
	chunkIndex := 0

	for {
		n, err := io.ReadFull(reader, buf)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
			return nil, fmt.Errorf("read error: %w", err)
		}

		if n == 0 {
			break
		}

		_, err = c.UploadChunk(ctx, session.ID, chunkIndex, buf[:n])
		if err != nil {
			return nil, fmt.Errorf("chunk %d upload failed: %w", chunkIndex, err)
		}

		uploaded += int64(n)
		chunkIndex++

		if progress != nil {
			progress(uploaded, totalSize)
		}

		if n < int(chunkSize) {
			break
		}
	}

	if err := c.CompleteUpload(ctx, session.ID); err != nil {
		return nil, err
	}

	return session, nil
}

// Settings and Health Operations

// GetStorageUsage gets storage usage for the tenant
func (c *Client) GetStorageUsage(ctx context.Context) (*StorageUsage, error) {
	var result apiResponse[StorageUsage]
	if err := c.doJSON(ctx, "GET", "/api/v1/settings/usage", nil, &result); err != nil {
		return nil, err
	}
	return &result.Result, nil
}

// Health checks the service health
func (c *Client) Health(ctx context.Context) error {
	resp, err := c.doRequest(ctx, "GET", "/health", nil, "")
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("service unhealthy")
	}
	return nil
}

// StorageHealth checks storage provider health
func (c *Client) StorageHealth(ctx context.Context) (map[string]bool, error) {
	var result apiResponse[map[string]bool]
	if err := c.doJSON(ctx, "GET", "/health/storage", nil, &result); err != nil {
		return nil, err
	}
	return result.Result, nil
}
