// internal\models\display.go
package models

import (
	"strings"
	"time"
)

// XiboTime is a custom time type that can handle Xibo's datetime format
type XiboTime struct {
	time.Time
}

// UnmarshalJSON implements json.Unmarshaler for XiboTime
func (xt *XiboTime) UnmarshalJSON(data []byte) error {
	// Remove quotes from the JSON string
	str := strings.Trim(string(data), `"`)

	// Handle null/empty values
	if str == "" || str == "null" || str == "<nil>" {
		xt.Time = time.Time{}
		return nil
	}

	// Try parsing the Xibo datetime format: "2025-11-10 13:03:58"
	if t, err := time.Parse("2006-01-02 15:04:05", str); err == nil {
		xt.Time = t
		return nil
	}

	// Try parsing ISO format as fallback
	if t, err := time.Parse(time.RFC3339, str); err == nil {
		xt.Time = t
		return nil
	}

	// If all parsing fails, set to zero time
	xt.Time = time.Time{}
	return nil
}

// MarshalJSON implements json.Marshaler for XiboTime
func (xt XiboTime) MarshalJSON() ([]byte, error) {
	if xt.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + xt.Format("2006-01-02 15:04:05") + `"`), nil
}

// TagLink represents a tag link object
type TagLink struct {
	Tag   string `json:"tag"`
	TagID int    `json:"tagId"`
	Value string `json:"value"`
}

// DisplayGroup represents a display group object (simplified for Display struct)
type DisplayGroup struct {
	DisplayGroupID int    `json:"displayGroupId"`
	DisplayGroup   string `json:"displayGroup"`
	Description    string `json:"description"`
}

// Display represents a Xibo display
type Display struct {
	// Core Display Information
	DisplayID     int    `json:"displayId"`
	Display       string `json:"display"`
	Description   string `json:"description"`
	DisplayTypeID int    `json:"displayTypeId,omitempty"`
	DisplayType   string `json:"displayType,omitempty"`

	// Location and Physical Properties
	VenueID    int     `json:"venueId,omitempty"`
	Address    string  `json:"address,omitempty"`
	IsMobile   int     `json:"isMobile,omitempty"`
	IsOutdoor  int     `json:"isOutdoor,omitempty"`
	Languages  string  `json:"languages,omitempty"`
	ScreenSize int     `json:"screenSize,omitempty"`
	Latitude   float64 `json:"latitude,omitempty"`
	Longitude  float64 `json:"longitude,omitempty"`
	TimeZone   string  `json:"timeZone,omitempty"`

	// Commercial and Analytics
	CustomID           string  `json:"customId,omitempty"`
	CostPerPlay        float64 `json:"costPerPlay,omitempty"`
	ImpressionsPerPlay float64 `json:"impressionsPerPlay,omitempty"`

	// Reference Fields
	Ref1 string `json:"ref1,omitempty"`
	Ref2 string `json:"ref2,omitempty"`
	Ref3 string `json:"ref3,omitempty"`
	Ref4 string `json:"ref4,omitempty"`
	Ref5 string `json:"ref5,omitempty"`

	// Layout and Content
	DefaultLayoutID int    `json:"defaultLayoutId"`
	CurrentLayoutID int    `json:"currentLayoutId,omitempty"`
	CurrentLayout   string `json:"currentLayout,omitempty"`
	DefaultLayout   string `json:"defaultLayout,omitempty"`
	IncSchedule     int    `json:"incSchedule,omitempty"`

	// Licensing and Authentication
	License           string `json:"license"`
	Licensed          int    `json:"licensed"`
	CommercialLicence int    `json:"commercialLicence,omitempty"`

	// Timestamps (using XiboTime for proper handling)
	AuditingUntil            XiboTime `json:"auditingUntil,omitempty"`
	LastAccessed             XiboTime `json:"lastAccessed,omitempty"`
	LastChanged              XiboTime `json:"lastChanged,omitempty"`
	LastWakeOnLanCommandSent XiboTime `json:"lastWakeOnLanCommandSent,omitempty"`
	CreatedDt                string   `json:"createdDt,omitempty"`
	ModifiedDt               string   `json:"modifiedDt,omitempty"`

	// Connection and Status
	LoggedIn             int    `json:"loggedIn,omitempty"`
	ClientAddress        string `json:"clientAddress,omitempty"`
	MacAddress           string `json:"macAddress,omitempty"`
	LanIpAddress         string `json:"lanIpAddress,omitempty"`
	MediaInventoryStatus int    `json:"mediaInventoryStatus,omitempty"`
	LastCommandSuccess   int    `json:"lastCommandSuccess,omitempty"`

	// Network and Mac Address Management
	NumberOfMacAddressChanges int `json:"numberOfMacAddressChanges,omitempty"`

	// Wake on LAN Configuration
	WakeOnLanEnabled int    `json:"wakeOnLanEnabled,omitempty"`
	WakeOnLanTime    string `json:"wakeOnLanTime,omitempty"`
	BroadCastAddress string `json:"broadCastAddress,omitempty"`
	SecureOn         string `json:"secureOn,omitempty"`
	Cidr             string `json:"cidr,omitempty"`

	// Client Information
	ClientType    string `json:"clientType,omitempty"`
	ClientVersion string `json:"clientVersion,omitempty"`
	ClientCode    int    `json:"clientCode,omitempty"`
	DeviceName    string `json:"deviceName,omitempty"`

	// Hardware Information
	OSVersion    string `json:"osVersion,omitempty"`
	OSSdk        string `json:"osSdk,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	Brand        string `json:"brand,omitempty"`
	Model        string `json:"model,omitempty"`

	// Display Configuration
	DisplayProfileID    int    `json:"displayProfileId,omitempty"`
	Orientation         string `json:"orientation,omitempty"`
	Resolution          string `json:"resolution,omitempty"`
	ScreenShotRequested int    `json:"screenShotRequested,omitempty"`

	// Storage Information
	StorageAvailableSpace string `json:"storageAvailableSpace,omitempty"`
	StorageTotalSpace     string `json:"storageTotalSpace,omitempty"`

	// Alerts and Notifications
	EmailAlert   int `json:"emailAlert,omitempty"`
	AlertTimeout int `json:"alertTimeout,omitempty"`
	CountFaults  int `json:"countFaults,omitempty"`

	// Groups and Organization
	DisplayGroupID      int            `json:"displayGroupId,omitempty"`
	DisplayGroups       []DisplayGroup `json:"displayGroups,omitempty"`
	SyncGroupID         int            `json:"syncGroupId,omitempty"`
	FolderID            int            `json:"folderId,omitempty"`
	PermissionsFolderID int            `json:"permissionsFolderId,omitempty"`

	// Tags and Metadata
	Tags []TagLink `json:"tags,omitempty"`

	// Configuration and Overrides
	OverrideConfig interface{} `json:"overrideConfig,omitempty"`
	BandwidthLimit int         `json:"bandwidthLimit,omitempty"`

	// CMS Integration
	NewCmsAddress string `json:"newCmsAddress,omitempty"`
	NewCmsKey     string `json:"newCmsKey,omitempty"`

	// XMR (Message Relay)
	XmrChannel string `json:"xmrChannel,omitempty"`
	XmrPubKey  string `json:"xmrPubKey,omitempty"`

	// Remote Access
	TeamViewerSerial string `json:"teamViewerSerial,omitempty"`
	WebkeySerial     string `json:"webkeySerial,omitempty"`

	// Permissions
	GroupsWithPermissions string `json:"groupsWithPermissions,omitempty"`

	// Legacy/Additional Fields (keeping for backward compatibility)
	Incognito         int    `json:"incognito,omitempty"`
	IsAuditing        int    `json:"isAuditing,omitempty"`
	Email             string `json:"email,omitempty"`
	DisplayProfile    string `json:"displayProfile,omitempty"`
	Thumbnail         string `json:"thumbnail,omitempty"`
	Status            int    `json:"status,omitempty"`
	StatusDescription string `json:"statusDescription,omitempty"`
}

// DisplayCreateRequest represents a request to create a new display
type DisplayCreateRequest struct {
	// Core Display Information
	Display       string `json:"display"`
	Description   string `json:"description,omitempty"`
	DisplayTypeID int    `json:"displayTypeId,omitempty"`

	// Location and Physical Properties
	VenueID    int     `json:"venueId,omitempty"`
	Address    string  `json:"address,omitempty"`
	IsMobile   int     `json:"isMobile,omitempty"`
	IsOutdoor  int     `json:"isOutdoor,omitempty"`
	Languages  string  `json:"languages,omitempty"`
	ScreenSize int     `json:"screenSize,omitempty"`
	Latitude   float64 `json:"latitude,omitempty"`
	Longitude  float64 `json:"longitude,omitempty"`
	TimeZone   string  `json:"timeZone,omitempty"`

	// Commercial and Analytics
	CustomID           string  `json:"customId,omitempty"`
	CostPerPlay        float64 `json:"costPerPlay,omitempty"`
	ImpressionsPerPlay float64 `json:"impressionsPerPlay,omitempty"`

	// Reference Fields
	Ref1 string `json:"ref1,omitempty"`
	Ref2 string `json:"ref2,omitempty"`
	Ref3 string `json:"ref3,omitempty"`
	Ref4 string `json:"ref4,omitempty"`
	Ref5 string `json:"ref5,omitempty"`

	// Layout and Content
	DefaultLayoutID int `json:"defaultLayoutId,omitempty"`
	IncSchedule     int `json:"incSchedule,omitempty"`

	// Licensing and Authentication
	License           string `json:"license,omitempty"`
	Licensed          int    `json:"licensed,omitempty"`
	CommercialLicence int    `json:"commercialLicence,omitempty"`

	// Timestamps
	AuditingUntil string `json:"auditingUntil,omitempty"`

	// Alerts and Notifications
	EmailAlert   int `json:"emailAlert,omitempty"`
	AlertTimeout int `json:"alertTimeout,omitempty"`

	// Wake on LAN Configuration
	WakeOnLanEnabled int    `json:"wakeOnLanEnabled,omitempty"`
	WakeOnLanTime    string `json:"wakeOnLanTime,omitempty"`
	BroadCastAddress string `json:"broadCastAddress,omitempty"`
	SecureOn         string `json:"secureOn,omitempty"`
	Cidr             string `json:"cidr,omitempty"`

	// Display Configuration
	DisplayProfileID int    `json:"displayProfileId,omitempty"`
	Orientation      string `json:"orientation,omitempty"`

	// Groups and Organization
	FolderID int `json:"folderId,omitempty"`

	// Tags and Metadata
	Tags string `json:"tags,omitempty"`

	// Configuration and Overrides
	OverrideConfig string `json:"overrideConfig,omitempty"`
	BandwidthLimit int    `json:"bandwidthLimit,omitempty"`

	// CMS Integration
	NewCmsAddress string `json:"newCmsAddress,omitempty"`
	NewCmsKey     string `json:"newCmsKey,omitempty"`

	// Remote Access
	TeamViewerSerial string `json:"teamViewerSerial,omitempty"`
	WebkeySerial     string `json:"webkeySerial,omitempty"`

	// Legacy/Additional Fields (keeping for backward compatibility)
	Incognito     int    `json:"incognito,omitempty"`
	IsAuditing    int    `json:"isAuditing,omitempty"`
	Email         string `json:"email,omitempty"`
	OrientationID int    `json:"orientationId,omitempty"` // Legacy field
	Webkey        string `json:"webkey,omitempty"`        // Legacy field
}

// DisplayUpdateRequest represents a request to update a display
type DisplayUpdateRequest struct {
	// Core Display Information
	Display       string `json:"display,omitempty"`
	Description   string `json:"description,omitempty"`
	DisplayTypeID int    `json:"displayTypeId,omitempty"`

	// Location and Physical Properties
	VenueID    int     `json:"venueId,omitempty"`
	Address    string  `json:"address,omitempty"`
	IsMobile   int     `json:"isMobile,omitempty"`
	IsOutdoor  int     `json:"isOutdoor,omitempty"`
	Languages  string  `json:"languages,omitempty"`
	ScreenSize int     `json:"screenSize,omitempty"`
	Latitude   float64 `json:"latitude,omitempty"`
	Longitude  float64 `json:"longitude,omitempty"`
	TimeZone   string  `json:"timeZone,omitempty"`

	// Commercial and Analytics
	CustomID           string  `json:"customId,omitempty"`
	CostPerPlay        float64 `json:"costPerPlay,omitempty"`
	ImpressionsPerPlay float64 `json:"impressionsPerPlay,omitempty"`

	// Reference Fields
	Ref1 string `json:"ref1,omitempty"`
	Ref2 string `json:"ref2,omitempty"`
	Ref3 string `json:"ref3,omitempty"`
	Ref4 string `json:"ref4,omitempty"`
	Ref5 string `json:"ref5,omitempty"`

	// Layout and Content
	DefaultLayoutID int `json:"defaultLayoutId,omitempty"`
	IncSchedule     int `json:"incSchedule,omitempty"`

	// Licensing and Authentication
	License           string `json:"license,omitempty"`
	Licensed          int    `json:"licensed,omitempty"`
	CommercialLicence int    `json:"commercialLicence,omitempty"`

	// Timestamps
	AuditingUntil string `json:"auditingUntil,omitempty"`

	// Alerts and Notifications
	EmailAlert   int `json:"emailAlert,omitempty"`
	AlertTimeout int `json:"alertTimeout,omitempty"`

	// Wake on LAN Configuration
	WakeOnLanEnabled int    `json:"wakeOnLanEnabled,omitempty"`
	WakeOnLanTime    string `json:"wakeOnLanTime,omitempty"`
	BroadCastAddress string `json:"broadCastAddress,omitempty"`
	SecureOn         string `json:"secureOn,omitempty"`
	Cidr             string `json:"cidr,omitempty"`

	// Display Configuration
	DisplayProfileID int    `json:"displayProfileId,omitempty"`
	Orientation      string `json:"orientation,omitempty"`

	// Groups and Organization
	FolderID int `json:"folderId,omitempty"`

	// Tags and Metadata
	Tags string `json:"tags,omitempty"`

	// Configuration and Overrides
	OverrideConfig string `json:"overrideConfig,omitempty"`
	BandwidthLimit int    `json:"bandwidthLimit,omitempty"`

	// CMS Integration
	NewCmsAddress string `json:"newCmsAddress,omitempty"`
	NewCmsKey     string `json:"newCmsKey,omitempty"`

	// Remote Access
	TeamViewerSerial string `json:"teamViewerSerial,omitempty"`
	WebkeySerial     string `json:"webkeySerial,omitempty"`

	// Clear cached data and rekey options
	ClearCachedData int `json:"clearCachedData,omitempty"`
	RekeyXmr        int `json:"rekeyXmr,omitempty"`

	// Legacy/Additional Fields (keeping for backward compatibility)
	Incognito     int    `json:"incognito,omitempty"`
	IsAuditing    int    `json:"isAuditing,omitempty"`
	Email         string `json:"email,omitempty"`
	OrientationID int    `json:"orientationId,omitempty"` // Legacy field
	Webkey        string `json:"webkey,omitempty"`        // Legacy field
}

// DisplayListOptions represents options for listing displays
type DisplayListOptions struct {
	DisplayID       int    `json:"displayId,omitempty"`
	DisplayGroupID  int    `json:"displayGroupId,omitempty"`
	Display         string `json:"display,omitempty"`
	MacAddress      string `json:"macAddress,omitempty"`
	ClientVersion   string `json:"clientVersion,omitempty"`
	ClientType      string `json:"clientType,omitempty"`
	ClientCode      int    `json:"clientCode,omitempty"`
	Authorised      int    `json:"authorised,omitempty"`
	LoggedIn        int    `json:"loggedIn,omitempty"`
	LastAccessed    string `json:"lastAccessed,omitempty"`
	Embed           string `json:"embed,omitempty"`
	Tags            string `json:"tags,omitempty"`
	ExactTags       int    `json:"exactTags,omitempty"`
	LogicalOperator string `json:"logicalOperator,omitempty"`
}

// DisplayStatus represents display status information
type DisplayStatus struct {
	DisplayID         int       `json:"displayId"`
	Status            int       `json:"status"`
	StatusDescription string    `json:"statusDescription"`
	LastAccessed      time.Time `json:"lastAccessed"`
	LoggedIn          int       `json:"loggedIn"`
	Licensed          int       `json:"licensed"`
}

// DisplayScreenshot represents a display screenshot
type DisplayScreenshot struct {
	DisplayID   int    `json:"displayId"`
	ScreenShot  string `json:"screenShot"`
	RequestDate string `json:"requestDate"`
}

// DisplayCommand represents a command sent to a display
type DisplayCommand struct {
	DisplayID   int    `json:"displayId"`
	Command     string `json:"command"`
	CommandID   int    `json:"commandId"`
	Success     int    `json:"success"`
	RequestDate string `json:"requestDate"`
}
