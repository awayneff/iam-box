// cmd/root.go

package cmd

import (
	"fmt"
	"iam-box/app/database"
	"log"
	"os"

	"github.com/spf13/cobra"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	dbHost     string
	dbUser     string
	dbPassword string
	dbName     string
	dbPort     string
	dbSSLMode  string

	apiKey     string
	readAPIKey string
)

var rootCmd = &cobra.Command{
	Use:   "iam-box",
	Short: "IAM authorization service",
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dbHost, "db-host", envOr("IAM_DB_HOST", "localhost"), "database host")
	rootCmd.PersistentFlags().StringVar(&dbUser, "db-user", envOr("IAM_DB_USER", "iam_user"), "database user")
	rootCmd.PersistentFlags().StringVar(&dbPassword, "db-password", envOr("IAM_DB_PASSWORD", "iam_password"), "database password")
	rootCmd.PersistentFlags().StringVar(&dbName, "db-name", envOr("IAM_DB_NAME", "iam_db"), "database name")
	rootCmd.PersistentFlags().StringVar(&dbPort, "db-port", envOr("IAM_DB_PORT", "5432"), "database port")
	rootCmd.PersistentFlags().StringVar(&dbSSLMode, "db-sslmode", envOr("IAM_DB_SSLMODE", "disable"), "database ssl mode")

	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", envOr("IAM_API_KEY", ""), "admin API key (required by the server)")
	rootCmd.PersistentFlags().StringVar(&readAPIKey, "read-api-key", envOr("IAM_READ_API_KEY", ""), "read-only API key (optional, defaults to admin key)")
}

func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func initDB() *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		dbHost, dbUser, dbPassword, dbName, dbPort, dbSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	return db
}
