// cmd/server.go

package cmd

import (
	"context"
	"errors"
	"iam-box/app/controllers"
	appmw "iam-box/app/middleware"
	"iam-box/app/repository"
	"iam-box/app/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/spf13/cobra"
)

var port string

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start IAM API server",
	Run: func(cmd *cobra.Command, args []string) {
		if apiKey == "" {
			log.Fatal("an admin API key is required: pass --api-key or set IAM_API_KEY")
		}

		db := initDB()

		permissionRepo := repository.NewPermissionRepository(db)
		decisionRepo := repository.NewDecisionRepository(db)

		permissionService := service.NewPermissionService(*permissionRepo, *decisionRepo)
		decisionService := service.NewDecisionService(*decisionRepo)

		permissionsController := controllers.NewPermissionController(*permissionService)
		decisionController := controllers.NewDecisionController(*decisionService)

		auth := appmw.NewAuth(apiKey, readAPIKey)

		r := chi.NewRouter()
		r.Use(chimw.RequestID)
		r.Use(chimw.RealIP)
		r.Use(chimw.Logger)
		r.Use(chimw.Recoverer)
		r.Use(chimw.Timeout(30 * time.Second))

		r.Route("/api/v1", func(r chi.Router) {
			r.Route("/permissions", func(r chi.Router) {
				r.Group(func(r chi.Router) {
					r.Use(auth.Admin)
					r.Post("/grant", permissionsController.Grant)
					r.Delete("/revoke", permissionsController.Revoke)
				})

				r.Group(func(r chi.Router) {
					r.Use(auth.Read)
					r.Get("/{user_id}", permissionsController.GetByUser)
					r.Post("/can", permissionsController.Check)
				})
			})

			r.Group(func(r chi.Router) {
				r.Use(auth.Read)
				r.Get("/decisions", decisionController.List)
				r.Get("/decisions/", decisionController.List)
			})
		})

		r.Get("/_core/health", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ok"}`))
		})

		srv := &http.Server{
			Addr:              ":" + port,
			Handler:           r,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		}

		go func() {
			log.Printf("IAM server listening on %s", srv.Addr)
			if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				log.Fatalf("server error: %v", err)
			}
		}()

		stopCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		<-stopCtx.Done()

		log.Println("shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	},
}

func init() {
	serverCmd.Flags().StringVarP(&port, "port", "p", envOr("IAM_PORT", "8080"), "port to listen on")
	rootCmd.AddCommand(serverCmd)
}
