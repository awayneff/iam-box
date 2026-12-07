// cmd/revoke.go

package cmd

import (
	"context"
	"fmt"

	"iam-box/app/repository"
	"iam-box/app/service"

	"github.com/spf13/cobra"
)

var revokeCmd = &cobra.Command{
	Use:   "revoke [user_id] [action] [resource_type] [resource_id]",
	Short: "Revoke a permission from a user",
	Args:  cobra.RangeArgs(3, 4),
	Run: func(cmd *cobra.Command, args []string) {
		db := initDB()
		permissionRepo := repository.NewPermissionRepository(db)
		decisionRepo := repository.NewDecisionRepository(db)
		permissionService := service.NewPermissionService(*permissionRepo, *decisionRepo)

		userID := args[0]
		action := args[1]
		resourceType := args[2]

		// accept wildcard, same rules as grant
		var resourceID *string
		if len(args) == 4 && args[3] != "" && args[3] != "null" {
			resourceID = &args[3]
		}

		if err := permissionService.Revoke(context.Background(), userID, action, resourceType, resourceID); err != nil {
			fmt.Printf("❌ Failed: %v\n", err)
			return
		}

		if resourceID != nil {
			fmt.Printf("✅ Revoked %s on %s/%s from user %s\n", action, resourceType, *resourceID, userID)
			return
		}

		fmt.Printf("✅ Revoked %s on %s/* from user %s\n", action, resourceType, userID)
	},
}

func init() {
	rootCmd.AddCommand(revokeCmd)
}
