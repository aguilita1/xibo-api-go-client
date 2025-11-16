// examples/basic_usage.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aguilita1/xibo-cms-api-go-client/internal/models"
	"github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi"
	"github.com/aguilita1/xibo-cms-api-go-client/pkg/xibocmsapi/endpoints"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if present
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	// Create a new client configuration
	config := xibocmsapi.DefaultConfig().
		WithBaseURL(os.Getenv("XIBO_BASE_URL")).
		WithOAuth2Credentials(
			os.Getenv("XIBO_CLIENT_ID"),
			os.Getenv("XIBO_CLIENT_SECRET"),
			os.Getenv("XIBO_TOKEN_URL"),
			os.Getenv("XIBO_AUTH_URL"),
		).
		WithTimeout(30*time.Second).
		WithRetryConfig(3, 2*time.Second).
		WithDebug(true)

	// Create a new client
	client, err := xibocmsapi.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Printf("failed to close client: %v", err)
		}
	}()

	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Authenticate using client credentials flow
	fmt.Println("Authenticating with Xibo CMS...")
	if err := client.Authenticate(ctx); err != nil {
		log.Fatalf("Authentication failed: %v", err)
	}
	fmt.Println("Authentication successful!")

	// Check if authenticated
	if !client.IsAuthenticated() {
		log.Fatal("Client is not authenticated")
	}

	// Create displays service
	displaysService := endpoints.NewDisplaysService(client)

	// Example 1: List all displays
	fmt.Println("\n--- Listing all displays ---")

	displays, pagination, err := displaysService.List(ctx, nil)
	if err != nil {
		log.Printf("Failed to list displays: %v", err)
	} else {
		fmt.Printf("Found %d displays\n", len(displays))
		if pagination != nil {
			fmt.Printf("Pagination: Page %d of %d (Total: %d)\n",
				pagination.CurrentPage, pagination.TotalPages, pagination.Total)
		}

		for i, display := range displays {
			fmt.Printf("  %d. %s (ID: %d, Status: %s)\n",
				i+1, display.Display, display.DisplayID, display.StatusDescription)
		}
	}

	// Example 2: List displays with filters
	fmt.Println("\n--- Listing authorized displays ---")
	listOpts := &models.DisplayListOptions{
		Authorised: 1, // Only authorized displays
		LoggedIn:   1, // Only logged in displays
	}

	authorizedDisplays, _, err := displaysService.List(ctx, listOpts)
	if err != nil {
		log.Printf("Failed to list authorized displays: %v", err)
	} else {
		fmt.Printf("Found %d authorized displays\n", len(authorizedDisplays))
		for i, display := range authorizedDisplays {
			fmt.Printf("  %d. %s (Last Accessed: %v)\n",
				i+1, display.Display, display.LastAccessed)
		}
	}

	// Example 3: Get a specific display (if any displays exist)
	if len(displays) > 0 {
		displayID := displays[0].DisplayID
		fmt.Printf("\n--- Getting display details for ID %d ---\n", displayID)

		display, err := displaysService.Get(ctx, displayID)
		if err != nil {
			log.Printf("Failed to get display %d: %v", displayID, err)
		} else {
			// Print all available Display fields
			fmt.Println("=== CORE DISPLAY INFORMATION ===")
			fmt.Printf("Display ID: %d\n", display.DisplayID)
			fmt.Printf("Display Name: %s\n", display.Display)
			fmt.Printf("Description: %s\n", display.Description)
			fmt.Printf("Display Type ID: %d\n", display.DisplayTypeID)
			fmt.Printf("Display Type: %s\n", display.DisplayType)

			fmt.Println("\n=== LOCATION AND PHYSICAL PROPERTIES ===")
			fmt.Printf("Venue ID: %d\n", display.VenueID)
			fmt.Printf("Address: %s\n", display.Address)
			fmt.Printf("Is Mobile: %d\n", display.IsMobile)
			fmt.Printf("Is Outdoor: %d\n", display.IsOutdoor)
			fmt.Printf("Languages: %s\n", display.Languages)
			fmt.Printf("Screen Size: %d\n", display.ScreenSize)
			fmt.Printf("Latitude: %.6f\n", display.Latitude)
			fmt.Printf("Longitude: %.6f\n", display.Longitude)
			fmt.Printf("Time Zone: %s\n", display.TimeZone)

			fmt.Println("\n=== COMMERCIAL AND ANALYTICS ===")
			fmt.Printf("Custom ID: %s\n", display.CustomID)
			fmt.Printf("Cost Per Play: %.2f\n", display.CostPerPlay)
			fmt.Printf("Impressions Per Play: %.2f\n", display.ImpressionsPerPlay)

			fmt.Println("\n=== REFERENCE FIELDS ===")
			fmt.Printf("Ref1: %s\n", display.Ref1)
			fmt.Printf("Ref2: %s\n", display.Ref2)
			fmt.Printf("Ref3: %s\n", display.Ref3)
			fmt.Printf("Ref4: %s\n", display.Ref4)
			fmt.Printf("Ref5: %s\n", display.Ref5)

			fmt.Println("\n=== LAYOUT AND CONTENT ===")
			fmt.Printf("Default Layout ID: %d\n", display.DefaultLayoutID)
			fmt.Printf("Current Layout ID: %d\n", display.CurrentLayoutID)
			fmt.Printf("Current Layout: %s\n", display.CurrentLayout)
			fmt.Printf("Default Layout: %s\n", display.DefaultLayout)
			fmt.Printf("Include Schedule: %d\n", display.IncSchedule)

			fmt.Println("\n=== LICENSING AND AUTHENTICATION ===")
			fmt.Printf("License: %s\n", display.License)
			fmt.Printf("Licensed: %d\n", display.Licensed)
			fmt.Printf("Commercial Licence: %d\n", display.CommercialLicence)

			fmt.Println("\n=== TIMESTAMPS ===")
			fmt.Printf("Auditing Until: %v\n", display.AuditingUntil.Time)
			fmt.Printf("Last Accessed: %v\n", display.LastAccessed.Time)
			fmt.Printf("Last Changed: %v\n", display.LastChanged.Time)
			fmt.Printf("Last Wake On LAN Command Sent: %v\n", display.LastWakeOnLanCommandSent.Time)
			fmt.Printf("Created Date: %s\n", display.CreatedDt)
			fmt.Printf("Modified Date: %s\n", display.ModifiedDt)

			fmt.Println("\n=== CONNECTION AND STATUS ===")
			fmt.Printf("Logged In: %d\n", display.LoggedIn)
			fmt.Printf("Client Address: %s\n", display.ClientAddress)
			fmt.Printf("MAC Address: %s\n", display.MacAddress)
			fmt.Printf("LAN IP Address: %s\n", display.LanIpAddress)
			fmt.Printf("Media Inventory Status: %d\n", display.MediaInventoryStatus)
			fmt.Printf("Last Command Success: %d\n", display.LastCommandSuccess)
			fmt.Printf("Number of MAC Address Changes: %d\n", display.NumberOfMacAddressChanges)

			fmt.Println("\n=== WAKE ON LAN CONFIGURATION ===")
			fmt.Printf("Wake On LAN Enabled: %d\n", display.WakeOnLanEnabled)
			fmt.Printf("Wake On LAN Time: %s\n", display.WakeOnLanTime)
			fmt.Printf("Broadcast Address: %s\n", display.BroadCastAddress)
			fmt.Printf("Secure On: %s\n", display.SecureOn)
			fmt.Printf("CIDR: %s\n", display.Cidr)

			fmt.Println("\n=== CLIENT INFORMATION ===")
			fmt.Printf("Client Type: %s\n", display.ClientType)
			fmt.Printf("Client Version: %s\n", display.ClientVersion)
			fmt.Printf("Client Code: %d\n", display.ClientCode)
			fmt.Printf("Device Name: %s\n", display.DeviceName)

			fmt.Println("\n=== HARDWARE INFORMATION ===")
			fmt.Printf("OS Version: %s\n", display.OSVersion)
			fmt.Printf("OS SDK: %s\n", display.OSSdk)
			fmt.Printf("Manufacturer: %s\n", display.Manufacturer)
			fmt.Printf("Brand: %s\n", display.Brand)
			fmt.Printf("Model: %s\n", display.Model)

			fmt.Println("\n=== DISPLAY CONFIGURATION ===")
			fmt.Printf("Display Profile ID: %d\n", display.DisplayProfileID)
			fmt.Printf("Orientation: %s\n", display.Orientation)
			fmt.Printf("Resolution: %s\n", display.Resolution)
			fmt.Printf("Screenshot Requested: %d\n", display.ScreenShotRequested)

			fmt.Println("\n=== STORAGE INFORMATION ===")
			fmt.Printf("Storage Available Space: %s \n", display.StorageAvailableSpace)
			fmt.Printf("Storage Total Space: %s \n", display.StorageTotalSpace)

			fmt.Println("\n=== ALERTS AND NOTIFICATIONS ===")
			fmt.Printf("Email Alert: %d\n", display.EmailAlert)
			fmt.Printf("Alert Timeout: %d\n", display.AlertTimeout)
			fmt.Printf("Count Faults: %d\n", display.CountFaults)

			fmt.Println("\n=== GROUPS AND ORGANIZATION ===")
			fmt.Printf("Display Group ID: %d\n", display.DisplayGroupID)
			fmt.Printf("Sync Group ID: %d\n", display.SyncGroupID)
			fmt.Printf("Folder ID: %d\n", display.FolderID)
			fmt.Printf("Permissions Folder ID: %d\n", display.PermissionsFolderID)
			fmt.Printf("Display Groups Count: %d\n", len(display.DisplayGroups))
			for i, group := range display.DisplayGroups {
				fmt.Printf("  Group %d: %s (ID: %d)\n", i+1, group.DisplayGroup, group.DisplayGroupID)
			}

			fmt.Println("\n=== TAGS AND METADATA ===")
			fmt.Printf("Tags Count: %d\n", len(display.Tags))
			for i, tag := range display.Tags {
				fmt.Printf("  Tag %d: %s (ID: %d, Value: %s)\n", i+1, tag.Tag, tag.TagID, tag.Value)
			}

			fmt.Println("\n=== CONFIGURATION AND OVERRIDES ===")
			fmt.Printf("Override Config: %v\n", display.OverrideConfig)
			fmt.Printf("Bandwidth Limit: %d\n", display.BandwidthLimit)

			fmt.Println("\n=== CMS INTEGRATION ===")
			fmt.Printf("New CMS Address: %s\n", display.NewCmsAddress)
			fmt.Printf("New CMS Key: %s\n", display.NewCmsKey)

			fmt.Println("\n=== XMR (MESSAGE RELAY) ===")
			fmt.Printf("XMR Channel: %s\n", display.XmrChannel)
			fmt.Printf("XMR Public Key: %s\n", display.XmrPubKey)

			fmt.Println("\n=== REMOTE ACCESS ===")
			fmt.Printf("TeamViewer Serial: %s\n", display.TeamViewerSerial)
			fmt.Printf("Webkey Serial: %s\n", display.WebkeySerial)

			fmt.Println("\n=== PERMISSIONS ===")
			fmt.Printf("Groups With Permissions: %s\n", display.GroupsWithPermissions)

			fmt.Println("\n=== LEGACY/ADDITIONAL FIELDS ===")
			fmt.Printf("Incognito: %d\n", display.Incognito)
			fmt.Printf("Is Auditing: %d\n", display.IsAuditing)
			fmt.Printf("Email: %s\n", display.Email)
			fmt.Printf("Display Profile: %s\n", display.DisplayProfile)
			fmt.Printf("Thumbnail: %s\n", display.Thumbnail)
			fmt.Printf("Status: %d\n", display.Status)
			fmt.Printf("Status Description: %s\n", display.StatusDescription)
		}

		// Example 4: Get display status
		fmt.Printf("\n--- Getting status for display ID %d ---\n", displayID)
		status, err := displaysService.GetStatus(ctx, displayID)
		if err != nil {
			log.Printf("Failed to get display status: %v", err)
		} else {
			fmt.Printf("Status messages (%d):\n", len(status))
			for i, msg := range status {
				fmt.Printf("  %d. %s\n", i+1, msg)
			}
		}

		// Example 5: Update display description
		fmt.Printf("\n--- Update display ID %d's description ---\n", displayID)
		req := &models.DisplayUpdateRequest{
			Display:          "PT Entire Room",
			Description:      "test go-client",
			DefaultLayoutID:  505,
			Licensed:         1,
			License:          "4c819f3c-3053-392a-bd53-76fe657e3c88-2",
			IncSchedule:      0,
			EmailAlert:       0,
			WakeOnLanEnabled: 0,
		}
		display, err = displaysService.Update(ctx, displayID, req)
		if err != nil {
			log.Printf("Failed to get display status: %v", err)
		} else {
			fmt.Printf("Display ID: %d\n", display.DisplayID)
			fmt.Printf("Display Name: %s\n", display.Display)
			fmt.Printf("Description: %s\n", display.Description)
		}
	}

	// Example 6: Test additional display operations
	if len(displays) > 0 {
		displayID := displays[0].DisplayID

		// Test RequestScreenshot
		fmt.Printf("\n--- Requesting screenshot for display ID %d ---\n", displayID)
		if err := displaysService.RequestScreenshot(ctx, displayID); err != nil {
			log.Printf("Failed to request screenshot: %v", err)
		} else {
			fmt.Println("Screenshot requested successfully")
		}

		// Test LicenceCheck
		fmt.Printf("\n--- Checking licence for display ID %d ---\n", displayID)
		if err := displaysService.LicenceCheck(ctx, displayID); err != nil {
			log.Printf("Failed to check licence: %v", err)
		} else {
			fmt.Println("Licence check completed successfully")
		}

		// Test WakeOnLan
		fmt.Printf("\n--- Sending Wake-on-LAN to display ID %d ---\n", displayID)
		if err := displaysService.WakeOnLan(ctx, displayID); err != nil {
			log.Printf("Failed to send Wake-on-LAN: %v", err)
		} else {
			fmt.Println("Wake-on-LAN sent successfully")
		}
	}

	// Example 7: Direct API calls using the client
	fmt.Println("\n--- Making direct API calls ---")

	// Get server info
	aboutResp, err := client.Get(ctx, "about", nil)
	if err != nil {
		log.Printf("Failed to get server info: %v", err)
	} else {
		fmt.Printf("Server response status: %d\n", aboutResp.StatusCode)
		if aboutResp.Data != nil {
			fmt.Printf("Server info available\n")
		}
	}

	fmt.Println("\n--- Example completed successfully ---")
}
