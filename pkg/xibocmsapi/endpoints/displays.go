// pkg\xibocmsapi\endpoints\displays.go
package endpoints

import (
	"context"
	"fmt"
	"strconv"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/models"
	"github.com/aguilita1/xibo-cms-api-go-client/internal/utils"
	"github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi"
)

// DisplaysService handles display-related API operations
type DisplaysService struct {
	client xibocmsapi.Client
}

// NewDisplaysService creates a new displays service
func NewDisplaysService(client xibocmsapi.Client) *DisplaysService {
	return &DisplaysService{
		client: client,
	}
}

// List retrieves a list of displays
func (s *DisplaysService) List(ctx context.Context, opts *models.DisplayListOptions) ([]*models.Display, *xibocmsapi.PaginationMeta, error) {
	params := make(map[string]string)

	if opts != nil {
		if opts.DisplayID != 0 {
			params["displayId"] = strconv.Itoa(opts.DisplayID)
		}
		if opts.DisplayGroupID != 0 {
			params["displayGroupId"] = strconv.Itoa(opts.DisplayGroupID)
		}
		if opts.Display != "" {
			params["display"] = opts.Display
		}
		if opts.MacAddress != "" {
			params["macAddress"] = opts.MacAddress
		}
		if opts.ClientVersion != "" {
			params["clientVersion"] = opts.ClientVersion
		}
		if opts.ClientType != "" {
			params["clientType"] = opts.ClientType
		}
		if opts.ClientCode != 0 {
			params["clientCode"] = strconv.Itoa(opts.ClientCode)
		}
		if opts.Authorised != 0 {
			params["authorised"] = strconv.Itoa(opts.Authorised)
		}
		if opts.LoggedIn != 0 {
			params["loggedIn"] = strconv.Itoa(opts.LoggedIn)
		}
		if opts.LastAccessed != "" {
			params["lastAccessed"] = opts.LastAccessed
		}
		if opts.Embed != "" {
			params["embed"] = opts.Embed
		}
		if opts.Tags != "" {
			params["tags"] = opts.Tags
		}
		if opts.ExactTags != 0 {
			params["exactTags"] = strconv.Itoa(opts.ExactTags)
		}
		if opts.LogicalOperator != "" {
			params["logicalOperator"] = opts.LogicalOperator
		}
	}

	resp, err := s.client.Get(ctx, "display", params)
	if err != nil {
		return nil, nil, err
	}

	var displays []*models.Display
	if resp.Data != nil {
		// Handle different response formats
		switch data := resp.Data.(type) {
		case map[string]interface{}:
			// Standard JSON response with data array
			if dataArray, ok := data["data"].([]interface{}); ok {
				for _, item := range dataArray {
					if displayData, ok := item.(map[string]interface{}); ok {
						display := &models.Display{}
						if err := utils.MapToStruct(displayData, display); err == nil {
							displays = append(displays, display)
						}
					}
				}
			}
		case []interface{}:
			// Direct array response
			for _, item := range data {
				if displayData, ok := item.(map[string]interface{}); ok {
					display := &models.Display{}
					if err := utils.MapToStruct(displayData, display); err != nil {
						// Log the error but continue processing other displays
						fmt.Printf("Warning: Failed to map display data: %v\n", err)
					} else {
						displays = append(displays, display)
					}
				}
			}
		case string:
			// HTML or other non-JSON response - log for debugging
			if len(data) > 0 {
				// This might be an HTML error page or different API response format
				// For now, we'll return empty results but this helps with debugging
				fmt.Printf("Warning: unexpected string response from display API: %s\n", data)
			}
		}
	}

	return displays, resp.Meta.Pagination, nil
}

// Get retrieves a specific display by ID
func (s *DisplaysService) Get(ctx context.Context, displayID int) (*models.Display, error) {
	// Use the list endpoint with displayId filter since direct endpoint doesn't support GET method
	params := map[string]string{
		"displayId": strconv.Itoa(displayID),
	}

	resp, err := s.client.Get(ctx, "display", params)
	if err != nil {
		return nil, err
	}

	if resp.Data != nil {
		// Handle different response formats
		switch data := resp.Data.(type) {
		case map[string]interface{}:
			// Standard JSON response with data array
			if dataArray, ok := data["data"].([]interface{}); ok {
				for _, item := range dataArray {
					if displayData, ok := item.(map[string]interface{}); ok {
						display := &models.Display{}
						if err := utils.MapToStruct(displayData, display); err == nil {
							if display.DisplayID == displayID {
								return display, nil
							}
						}
					}
				}
			}
		case []interface{}:
			// Direct array response
			for _, item := range data {
				if displayData, ok := item.(map[string]interface{}); ok {
					display := &models.Display{}
					if err := utils.MapToStruct(displayData, display); err == nil {
						if display.DisplayID == displayID {
							return display, nil
						}
					}
				}
			}
		}
	}

	return nil, &xibocmsapi.ValidationError{
		Field:   "displayID",
		Message: fmt.Sprintf("display with ID %d not found", displayID),
	}
}

// Update updates an existing display
func (s *DisplaysService) Update(ctx context.Context, displayID int, req *models.DisplayUpdateRequest) (*models.Display, error) {
	endpoint := fmt.Sprintf("display/%d", displayID)

	resp, err := s.client.Put(ctx, endpoint, req)
	if err != nil {
		return nil, err
	}

	var display *models.Display
	if resp.Data != nil {
		display = &models.Display{}
		if err := utils.MapToStruct(resp.Data, display); err != nil {
			return nil, &xibocmsapi.ValidationError{
				Field:   "response",
				Message: fmt.Sprintf("failed to parse display data: %v", err),
			}
		}
	}

	return display, nil
}

// Delete deletes a display
func (s *DisplaysService) Delete(ctx context.Context, displayID int) error {
	endpoint := fmt.Sprintf("display/%d", displayID)

	_, err := s.client.Delete(ctx, endpoint)
	return err
}

// ToggleAuthorise toggles the authorisation status of a display
func (s *DisplaysService) ToggleAuthorise(ctx context.Context, displayID int) error {
	endpoint := fmt.Sprintf("display/authorise/%d", displayID)

	_, err := s.client.Put(ctx, endpoint, nil)
	return err
}

// DefaultLayout sets the default layout for a display
func (s *DisplaysService) DefaultLayout(ctx context.Context, displayID, layoutID int) error {
	endpoint := fmt.Sprintf("display/defaultlayout/%d", displayID)

	body := map[string]interface{}{
		"layoutId": layoutID,
	}

	_, err := s.client.Put(ctx, endpoint, body)
	return err
}

// WakeOnLan sends a Wake-on-LAN command to a display
func (s *DisplaysService) WakeOnLan(ctx context.Context, displayID int) error {
	endpoint := fmt.Sprintf("display/wol/%d", displayID)

	_, err := s.client.Post(ctx, endpoint, nil)
	return err
}

// RequestScreenshot requests a screenshot from a display
func (s *DisplaysService) RequestScreenshot(ctx context.Context, displayID int) error {
	endpoint := fmt.Sprintf("display/requestscreenshot/%d", displayID)

	_, err := s.client.Put(ctx, endpoint, nil)
	return err
}

// GetStatus retrieves the status of a display
func (s *DisplaysService) GetStatus(ctx context.Context, displayID int) ([]string, error) {
	endpoint := fmt.Sprintf("display/status/%d", displayID)

	resp, err := s.client.Get(ctx, endpoint, nil)
	if err != nil {
		return nil, err
	}

	var status []string
	if resp.Data != nil {
		// Handle different response formats
		switch data := resp.Data.(type) {
		case []interface{}:
			for _, item := range data {
				if str, ok := item.(string); ok {
					status = append(status, str)
				}
			}
		case []string:
			status = data
		}
	}

	return status, nil
}

// LicenceCheck checks the licence status of a display
func (s *DisplaysService) LicenceCheck(ctx context.Context, displayID int) error {
	endpoint := fmt.Sprintf("display/licenceCheck/%d", displayID)

	_, err := s.client.Put(ctx, endpoint, nil)
	return err
}

// PurgeAll purges all data for a display
func (s *DisplaysService) PurgeAll(ctx context.Context, displayID int) error {
	endpoint := fmt.Sprintf("display/purgeAll/%d", displayID)

	_, err := s.client.Put(ctx, endpoint, nil)
	return err
}
