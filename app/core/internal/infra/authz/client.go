// Package authz provides OpenFGA-based authorization client.
package authz

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	fgaSdk "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"
)

// Config represents OpenFGA client configuration.
type Config struct {
	APIUrl  string
	StoreID string
	Timeout time.Duration
}

// Client wraps OpenFGA SDK client with high-level methods.
type Client struct {
	fga               *client.OpenFgaClient
	storeID           string
	authorizationModelID string
}

// NewClient creates a new OpenFGA client.
func NewClient(cfg *Config) (*Client, error) {
	if cfg.APIUrl == "" {
		return nil, fmt.Errorf("OpenFGA API URL is required")
	}

	if cfg.StoreID == "" {
		return nil, fmt.Errorf("OpenFGA StoreID is required")
	}

	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	httpClient := &http.Client{
		Timeout: timeout,
	}

	// First, get the latest authorization model ID
	tempCfg := client.ClientConfiguration{
		ApiUrl:     cfg.APIUrl,
		StoreId:    cfg.StoreID,
		HTTPClient: httpClient,
	}
	
	tempClient, err := client.NewSdkClient(&tempCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create temp OpenFGA client: %w", err)
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	modelsResp, err := tempClient.ReadAuthorizationModels(ctx).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to read authorization models: %w", err)
	}
	
	if len(modelsResp.GetAuthorizationModels()) == 0 {
		return nil, fmt.Errorf("no authorization models found in store")
	}
	
	authModelID := modelsResp.GetAuthorizationModels()[0].GetId()

	// Now create the final client with AuthorizationModelId set
	clientCfg := client.ClientConfiguration{
		ApiUrl:               cfg.APIUrl,
		StoreId:              cfg.StoreID,
		AuthorizationModelId: authModelID,
		HTTPClient:           httpClient,
	}

	fgaClient, err := client.NewSdkClient(&clientCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenFGA client: %w", err)
	}

	return &Client{
		fga:               fgaClient,
		storeID:           cfg.StoreID,
		authorizationModelID: authModelID,
	}, nil
}

// ==================== Permission Check ====================

// Check checks if a user has a relation to an object.
func (c *Client) Check(ctx context.Context, user, relation, object string) (bool, error) {
	body := client.ClientCheckRequest{
		User:     user,
		Relation: relation,
		Object:   object,
	}

	resp, err := c.fga.Check(ctx).Body(body).Execute()
	if err != nil {
		return false, fmt.Errorf("failed to check permission: %w", err)
	}

	return resp.GetAllowed(), nil
}

// CheckMenuAccess checks if a user can view a menu.
func (c *Client) CheckMenuAccess(ctx context.Context, userID, menuID int64) (bool, error) {
	return c.Check(ctx,
		fmt.Sprintf("user:%d", userID),
		"can_view",
		fmt.Sprintf("menu:%d", menuID),
	)
}

// CheckMenuEdit checks if a user can edit a menu.
func (c *Client) CheckMenuEdit(ctx context.Context, userID, menuID int64) (bool, error) {
	return c.Check(ctx,
		fmt.Sprintf("user:%d", userID),
		"can_edit",
		fmt.Sprintf("menu:%d", menuID),
	)
}

// CheckActionPermission checks if a user can execute an action.
func (c *Client) CheckActionPermission(ctx context.Context, userID int64, action string) (bool, error) {
	return c.Check(ctx,
		fmt.Sprintf("user:%d", userID),
		"can_execute",
		fmt.Sprintf("action:%s", action),
	)
}

// CheckDocumentAccess checks if a user has a specific permission on a document.
func (c *Client) CheckDocumentAccess(ctx context.Context, userID, docID int64, permission string) (bool, error) {
	return c.Check(ctx,
		fmt.Sprintf("user:%d", userID),
		permission,
		fmt.Sprintf("document:%d", docID),
	)
}

// CheckFileAccess checks if a user has a specific permission on a file.
func (c *Client) CheckFileAccess(ctx context.Context, userID, fileID int64, permission string) (bool, error) {
	return c.Check(ctx,
		fmt.Sprintf("user:%d", userID),
		permission,
		fmt.Sprintf("file:%d", fileID),
	)
}

// ==================== Relationship Write ====================

// Write writes a relationship tuple.
func (c *Client) Write(ctx context.Context, object, relation, user string) error {
	body := client.ClientWriteRequest{
		Writes: []client.ClientTupleKey{
			{
				User:     user,
				Relation: relation,
				Object:   object,
			},
		},
	}

	options := client.ClientWriteOptions{}
	if c.authorizationModelID != "" {
		options.AuthorizationModelId = &c.authorizationModelID
	}

	_, err := c.fga.Write(ctx).Options(options).Body(body).Execute()
	if err != nil {
		return fmt.Errorf("failed to write relationship: %w", err)
	}

	return nil
}

// Delete deletes a relationship tuple.
func (c *Client) Delete(ctx context.Context, object, relation, user string) error {
	body := client.ClientWriteRequest{
		Deletes: []client.ClientTupleKeyWithoutCondition{
			{
				User:     user,
				Relation: relation,
				Object:   object,
			},
		},
	}

	options := client.ClientWriteOptions{}
	if c.authorizationModelID != "" {
		options.AuthorizationModelId = &c.authorizationModelID
	}

	_, err := c.fga.Write(ctx).Options(options).Body(body).Execute()
	if err != nil {
		return fmt.Errorf("failed to delete relationship: %w", err)
	}

	return nil
}

// BatchWrite writes multiple relationship tuples in a single request.
func (c *Client) BatchWrite(ctx context.Context, tuples []Tuple) error {
	writes := make([]client.ClientTupleKey, 0, len(tuples))
	for _, t := range tuples {
		writes = append(writes, client.ClientTupleKey{
			User:     t.User,
			Relation: t.Relation,
			Object:   t.Object,
		})
	}

	body := client.ClientWriteRequest{
		Writes: writes,
	}

	options := client.ClientWriteOptions{}
	if c.authorizationModelID != "" {
		options.AuthorizationModelId = &c.authorizationModelID
	}

	_, err := c.fga.Write(ctx).Options(options).Body(body).Execute()
	if err != nil {
		return fmt.Errorf("failed to batch write relationships: %w", err)
	}

	return nil
}

// Tuple represents a relationship tuple.
type Tuple struct {
	Object   string
	Relation string
	User     string
}

// ==================== Role Management ====================

// AssignRole assigns a role to a user.
func (c *Client) AssignRole(ctx context.Context, userID, roleID int64) error {
	return c.Write(ctx,
		fmt.Sprintf("role:%d", roleID),
		"assignee",
		fmt.Sprintf("user:%d", userID),
	)
}

// RevokeRole revokes a role from a user.
func (c *Client) RevokeRole(ctx context.Context, userID, roleID int64) error {
	return c.Delete(ctx,
		fmt.Sprintf("role:%d", roleID),
		"assignee",
		fmt.Sprintf("user:%d", userID),
	)
}

// GetUserRoles gets all roles assigned to a user.
func (c *Client) GetUserRoles(ctx context.Context, userID int64) ([]int64, error) {
	objects, err := c.listObjects(ctx,
		fmt.Sprintf("user:%d", userID),
		"assignee",
		"role",
	)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(objects))
	for _, obj := range objects {
		// Parse "role:123" -> 123
		id, err := parseObjectID(obj, "role")
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// ListUsersForRole gets all users assigned to a specific role.
func (c *Client) ListUsersForRole(ctx context.Context, roleID int64) ([]int64, error) {
	body := client.ClientListUsersRequest{
		Object: fgaSdk.FgaObject{
			Type: "role",
			Id:   fmt.Sprintf("%d", roleID),
		},
		Relation: "assignee",
		UserFilters: []fgaSdk.UserTypeFilter{
			{Type: "user"},
		},
	}

	resp, err := c.fga.ListUsers(ctx).Body(body).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to list users for role: %w", err)
	}

	ids := make([]int64, 0, len(resp.GetUsers()))
	for _, user := range resp.GetUsers() {
		if user.Object == nil {
			continue
		}
		id, err := parseObjectID(fmt.Sprintf("%s:%s", user.Object.Type, user.Object.Id), "user")
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// CreateRole creates a role in OpenFGA with tenant association.
func (c *Client) CreateRole(ctx context.Context, roleID, tenantID int64) error {
	return c.Write(ctx,
		fmt.Sprintf("role:%d", roleID),
		"tenant",
		fmt.Sprintf("tenant:%d", tenantID),
	)
}

// DeleteRole deletes a role from OpenFGA.
func (c *Client) DeleteRole(ctx context.Context, roleID int64) error {
	// Note: This only removes the role-tenant relationship
	// You may need to delete all role assignments first
	return c.Delete(ctx,
		fmt.Sprintf("role:%d", roleID),
		"tenant",
		fmt.Sprintf("tenant:%d", 0), // This won't work, need a better approach
	)
}

// ==================== Menu Permissions ====================

// GrantMenuPermission grants a menu permission to a role.
// The role's assignees (users) will inherit this permission through the role#assignee relation.
func (c *Client) GrantMenuPermission(ctx context.Context, roleID, menuID int64, permission string) error {
	return c.Write(ctx,
		fmt.Sprintf("menu:%d", menuID),
		permission,
		fmt.Sprintf("role:%d#assignee", roleID),
	)
}

// RevokeMenuPermission revokes a menu permission from a role.
func (c *Client) RevokeMenuPermission(ctx context.Context, roleID, menuID int64, permission string) error {
	return c.Delete(ctx,
		fmt.Sprintf("menu:%d", menuID),
		permission,
		fmt.Sprintf("role:%d#assignee", roleID),
	)
}

// BatchWriteMenuPermissions batch writes and deletes menu permissions for a role.
func (c *Client) BatchWriteMenuPermissions(ctx context.Context, roleID int64, writes, deletes []int64, permission string) error {
	body := client.ClientWriteRequest{
		Writes: make([]client.ClientTupleKey, 0, len(writes)),
		Deletes: make([]client.ClientTupleKeyWithoutCondition, 0, len(deletes)),
	}

	// Add writes
	for _, menuID := range writes {
		body.Writes = append(body.Writes, client.ClientTupleKey{
			User:     fmt.Sprintf("role:%d#assignee", roleID),
			Relation: permission,
			Object:   fmt.Sprintf("menu:%d", menuID),
		})
	}

	// Add deletes
	for _, menuID := range deletes {
		body.Deletes = append(body.Deletes, client.ClientTupleKeyWithoutCondition{
			User:     fmt.Sprintf("role:%d#assignee", roleID),
			Relation: permission,
			Object:   fmt.Sprintf("menu:%d", menuID),
		})
	}

	options := client.ClientWriteOptions{}
	if c.authorizationModelID != "" {
		options.AuthorizationModelId = &c.authorizationModelID
	}

	_, err := c.fga.Write(ctx).Options(options).Body(body).Execute()
	if err != nil {
		return fmt.Errorf("failed to batch write menu permissions: %w", err)
	}

	return nil
}

// GetUserMenus gets all menus a user can view.
func (c *Client) GetUserMenus(ctx context.Context, userID int64) ([]int64, error) {
	objects, err := c.listObjects(ctx,
		fmt.Sprintf("user:%d", userID),
		"can_view",
		"menu",
	)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(objects))
	for _, obj := range objects {
		id, err := parseObjectID(obj, "menu")
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// GetRoleMenus gets all menus a role can view.
func (c *Client) GetRoleMenus(ctx context.Context, roleID int64) ([]int64, error) {
	user := fmt.Sprintf("role:%d#assignee", roleID)
	relation := "viewer"
	object := "menu:"
	var ids []int64
	var continuationToken string

	for {
		options := client.ClientReadOptions{}
		if continuationToken != "" {
			options.ContinuationToken = &continuationToken
		}

		resp, err := c.fga.Read(ctx).
			Body(client.ClientReadRequest{
				User:     &user,
				Relation: &relation,
				Object:   &object,
			}).
			Options(options).
			Execute()
		if err != nil {
			return nil, fmt.Errorf("failed to read role menus: %w", err)
		}

		for _, tuple := range resp.GetTuples() {
			id, err := parseObjectID(tuple.GetKey().Object, "menu")
			if err != nil {
				continue
			}
			ids = append(ids, id)
		}

		continuationToken = resp.GetContinuationToken()
		if continuationToken == "" {
			break
		}
	}

	return ids, nil
}

// ==================== Action Permissions ====================

// toActionID converts a permission code to OpenFGA action object ID.
// OpenFGA object IDs cannot contain colons, so we replace ":" with "_".
// Example: "role:view" -> "role_view"
func toActionID(code string) string {
	return strings.ReplaceAll(code, ":", "_")
}

// fromActionID converts an OpenFGA action object ID back to permission code.
// Example: "role_view" -> "role:view"
func fromActionID(actionID string) string {
	// Only replace the first underscore to handle cases like "role_assign_menus"
	// We need to find the position and replace carefully
	parts := strings.SplitN(actionID, "_", 2)
	if len(parts) == 2 {
		return parts[0] + ":" + parts[1]
	}
	return actionID
}

// GrantActionPermission grants an action permission to a role.
// The role's assignees (users) will inherit this permission through the role#assignee relation.
func (c *Client) GrantActionPermission(ctx context.Context, roleID int64, action string) error {
	return c.Write(ctx,
		fmt.Sprintf("action:%s", toActionID(action)),
		"permitted",
		fmt.Sprintf("role:%d#assignee", roleID),
	)
}

// RevokeActionPermission revokes an action permission from a role.
func (c *Client) RevokeActionPermission(ctx context.Context, roleID int64, action string) error {
	return c.Delete(ctx,
		fmt.Sprintf("action:%s", toActionID(action)),
		"permitted",
		fmt.Sprintf("role:%d#assignee", roleID),
	)
}

// BatchWriteActionPermissions batch writes and deletes action permissions for a role.
func (c *Client) BatchWriteActionPermissions(ctx context.Context, roleID int64, writes, deletes []string) error {
	body := client.ClientWriteRequest{
		Writes: make([]client.ClientTupleKey, 0, len(writes)),
		Deletes: make([]client.ClientTupleKeyWithoutCondition, 0, len(deletes)),
	}

	// Add writes
	for _, action := range writes {
		body.Writes = append(body.Writes, client.ClientTupleKey{
			User:     fmt.Sprintf("role:%d#assignee", roleID),
			Relation: "permitted",
			Object:   fmt.Sprintf("action:%s", toActionID(action)),
		})
	}

	// Add deletes
	for _, action := range deletes {
		body.Deletes = append(body.Deletes, client.ClientTupleKeyWithoutCondition{
			User:     fmt.Sprintf("role:%d#assignee", roleID),
			Relation: "permitted",
			Object:   fmt.Sprintf("action:%s", toActionID(action)),
		})
	}

	options := client.ClientWriteOptions{}
	if c.authorizationModelID != "" {
		options.AuthorizationModelId = &c.authorizationModelID
	}

	_, err := c.fga.Write(ctx).Options(options).Body(body).Execute()
	if err != nil {
		return fmt.Errorf("failed to batch write action permissions: %w", err)
	}

	return nil
}

// GetUserActions gets all actions a user can execute.
func (c *Client) GetUserActions(ctx context.Context, userID int64) ([]string, error) {
	objects, err := c.listObjects(ctx,
		fmt.Sprintf("user:%d", userID),
		"can_execute",
		"action",
	)
	if err != nil {
		return nil, err
	}

	actions := make([]string, 0, len(objects))
	for _, obj := range objects {
		// Parse "action:role_view" -> "role_view" -> "role:view"
		actionID := obj[7:] // Remove "action:" prefix
		actions = append(actions, fromActionID(actionID))
	}

	return actions, nil
}

// GetRoleActions gets all actions assigned to a role.
func (c *Client) GetRoleActions(ctx context.Context, roleID int64) ([]string, error) {
	objects, err := c.listObjects(ctx,
		fmt.Sprintf("role:%d#assignee", roleID),
		"permitted",
		"action",
	)
	if err != nil {
		return nil, err
	}

	actions := make([]string, 0, len(objects))
	for _, obj := range objects {
		// Parse "action:role_view" -> "role_view" -> "role:view"
		actionID := obj[7:] // Remove "action:" prefix
		actions = append(actions, fromActionID(actionID))
	}

	return actions, nil
}

// ==================== Tenant Management ====================

// AddTenantAdmin adds a user as tenant admin.
func (c *Client) AddTenantAdmin(ctx context.Context, tenantID, userID int64) error {
	// User belongs to tenant
	if err := c.Write(ctx,
		fmt.Sprintf("user:%d", userID),
		"tenant",
		fmt.Sprintf("tenant:%d", tenantID),
	); err != nil {
		return err
	}

	// User is tenant admin
	return c.Write(ctx,
		fmt.Sprintf("tenant:%d", tenantID),
		"admin",
		fmt.Sprintf("user:%d", userID),
	)
}

// AddTenantMember adds a user as tenant member.
func (c *Client) AddTenantMember(ctx context.Context, tenantID, userID int64) error {
	// User belongs to tenant
	if err := c.Write(ctx,
		fmt.Sprintf("user:%d", userID),
		"tenant",
		fmt.Sprintf("tenant:%d", tenantID),
	); err != nil {
		return err
	}

	// User is tenant member
	return c.Write(ctx,
		fmt.Sprintf("tenant:%d", tenantID),
		"member",
		fmt.Sprintf("user:%d", userID),
	)
}

// RemoveTenantMember removes a user from tenant.
func (c *Client) RemoveTenantMember(ctx context.Context, tenantID, userID int64) error {
	// Remove user-tenant relationship
	if err := c.Delete(ctx,
		fmt.Sprintf("user:%d", userID),
		"tenant",
		fmt.Sprintf("tenant:%d", tenantID),
	); err != nil {
		return err
	}

	// Remove tenant-member relationship
	return c.Delete(ctx,
		fmt.Sprintf("tenant:%d", tenantID),
		"member",
		fmt.Sprintf("user:%d", userID),
	)
}

// ==================== Document Permissions ====================

// SetDocumentOwner sets a user as document owner.
func (c *Client) SetDocumentOwner(ctx context.Context, docID, userID int64) error {
	return c.Write(ctx,
		fmt.Sprintf("document:%d", docID),
		"owner",
		fmt.Sprintf("user:%d", userID),
	)
}

// AddDocumentEditor adds a user as document editor.
func (c *Client) AddDocumentEditor(ctx context.Context, docID, userID int64) error {
	return c.Write(ctx,
		fmt.Sprintf("document:%d", docID),
		"editor",
		fmt.Sprintf("user:%d", userID),
	)
}

// AddDocumentViewer adds a user as document viewer.
func (c *Client) AddDocumentViewer(ctx context.Context, docID, userID int64) error {
	return c.Write(ctx,
		fmt.Sprintf("document:%d", docID),
		"viewer",
		fmt.Sprintf("user:%d", userID),
	)
}

// GetUserDocuments gets all documents a user can view.
func (c *Client) GetUserDocuments(ctx context.Context, userID int64) ([]int64, error) {
	objects, err := c.listObjects(ctx,
		fmt.Sprintf("user:%d", userID),
		"can_view",
		"document",
	)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(objects))
	for _, obj := range objects {
		id, err := parseObjectID(obj, "document")
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// ==================== Helper Methods ====================

// listObjects lists objects of a specific type that a user has a relation to.
func (c *Client) listObjects(ctx context.Context, user, relation, objectType string) ([]string, error) {
	body := client.ClientListObjectsRequest{
		User:     user,
		Relation: relation,
		Type:     objectType,
	}

	resp, err := c.fga.ListObjects(ctx).Body(body).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to list objects: %w", err)
	}

	return resp.GetObjects(), nil
}

// parseObjectID parses an object ID from a string like "role:123".
func parseObjectID(obj, prefix string) (int64, error) {
	expectedPrefix := prefix + ":"
	if len(obj) <= len(expectedPrefix) {
		return 0, fmt.Errorf("invalid object format: %s", obj)
	}

	if obj[:len(expectedPrefix)] != expectedPrefix {
		return 0, fmt.Errorf("invalid object prefix: expected %s, got %s", expectedPrefix, obj[:len(expectedPrefix)])
	}

	idStr := obj[len(expectedPrefix):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse object ID: %w", err)
	}

	return id, nil
}

// ==================== Initialization ====================

// CreateStore creates a new OpenFGA store.
func (c *Client) CreateStore(ctx context.Context, name string) (string, error) {
	body := client.ClientCreateStoreRequest{
		Name: name,
	}

	resp, err := c.fga.CreateStore(ctx).Body(body).Execute()
	if err != nil {
		return "", fmt.Errorf("failed to create store: %w", err)
	}

	return resp.GetId(), nil
}

// ReadAuthorizationModels reads all authorization models from the store.
func (c *Client) ReadAuthorizationModels(ctx context.Context) ([]string, error) {
	resp, err := c.fga.ReadAuthorizationModels(ctx).Execute()
	if err != nil {
		return nil, fmt.Errorf("failed to read authorization models: %w", err)
	}

	models := resp.GetAuthorizationModels()
	modelIDs := make([]string, 0, len(models))
	for _, model := range models {
		modelIDs = append(modelIDs, model.GetId())
	}

	return modelIDs, nil
}

// WriteAuthorizationModel uploads the authorization model to OpenFGA.
// The model parameter should be a JSON string matching the OpenFGA authorization model format.
// Example: Use fga model transform --file model.fga --output-format json to generate the JSON.
func (c *Client) WriteAuthorizationModel(ctx context.Context, modelJSON string) (string, error) {
	var body client.ClientWriteAuthorizationModelRequest
	if err := json.Unmarshal([]byte(modelJSON), &body); err != nil {
		return "", fmt.Errorf("failed to parse authorization model JSON: %w", err)
	}

	resp, err := c.fga.WriteAuthorizationModel(ctx).Body(body).Execute()
	if err != nil {
		return "", fmt.Errorf("failed to write authorization model: %w", err)
	}

	return resp.GetAuthorizationModelId(), nil
}

// EnsureStoreAndModel ensures the store and authorization model exist.
// If storeID is empty, it creates a new store.
// Returns the store ID and authorization model ID.
func (c *Client) EnsureStoreAndModel(ctx context.Context, storeID, modelName, model string) (string, string, error) {
	// If store ID is provided, use it
	if storeID != "" {
		// Verify the store exists by checking if we can list authorization models
		_, err := c.fga.ReadAuthorizationModels(ctx).Execute()
		if err != nil {
			return "", "", fmt.Errorf("failed to verify store: %w", err)
		}
	} else {
		// Create a new store
		newStoreID, err := c.CreateStore(ctx, modelName)
		if err != nil {
			return "", "", fmt.Errorf("failed to create store: %w", err)
		}
		storeID = newStoreID
	}

	// Upload the authorization model
	modelID, err := c.WriteAuthorizationModel(ctx, model)
	if err != nil {
		return storeID, "", fmt.Errorf("failed to write authorization model: %w", err)
	}

	return storeID, modelID, nil
}
