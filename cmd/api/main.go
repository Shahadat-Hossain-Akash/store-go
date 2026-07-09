package main

import (
	"log"
	"net/http"

	"store-go/internal/adapter"
	"store-go/internal/config"
	"store-go/internal/handler"
	"store-go/internal/service"
	"store-go/util"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	secretKey := util.GetEnv("SECRET_KEY", "secret")
	conf, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	store, err := adapter.New(conf)
	if err != nil {
		log.Fatalf("failed to create store: %v", err)
	}
	defer store.Close()

	svc := service.NewService(store)

	userHandler := handler.NewUserHandler(svc.User, svc.Role, secretKey)
	roleHandler := handler.NewRoleHandler(svc.Role)

	r := chi.NewRouter()
	tokenMaker := userHandler.TokenMaker

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Mount("/debug", middleware.Profiler())

	r.Route("/api/v1", func(r chi.Router) {

		r.Route("/user", func(r chi.Router) {
			// public
			r.Post("/", userHandler.CreateUser)

			// authenticated
			r.Group(func(r chi.Router) {
				r.Use(handler.GetAuthMiddleware(tokenMaker))
				r.Get("/{id}", userHandler.GetUserByID)
				r.Put("/{id}", userHandler.UpdateUser)
				r.Delete("/{id}", userHandler.DeleteUser)
				r.Get("/{id}/role", userHandler.GetUserRoles)
			})

			// admin only
			r.Group(func(r chi.Router) {
				r.Use(handler.GetAuthMiddleware(tokenMaker))
				r.Use(handler.RequireRole("admin", svc.User))
				r.Get("/", userHandler.ListUsers)
				r.Post("/{id}/role/{roleID}", userHandler.AssignUserRole)
				r.Delete("/{id}/role/{roleID}", userHandler.RemoveUserRole)
			})
		})

		r.Route("/auth", func(r chi.Router) {
			// public
			r.Post("/login", userHandler.LoginUser)

			// authenticated
			r.Group(func(r chi.Router) {
				r.Use(handler.GetAuthMiddleware(tokenMaker))
				r.Post("/logout", userHandler.LogoutUser)
			})
		})

		r.Route("/token", func(r chi.Router) {
			// public — client only holds a refresh token here, not an access token
			r.Post("/renew", userHandler.RenewSession)

			// authenticated
			r.Group(func(r chi.Router) {
				r.Use(handler.GetAuthMiddleware(tokenMaker))
				r.Post("/remove", userHandler.RevokeSession)
			})
		})

		r.Route("/role", func(r chi.Router) {
			// authenticated (read)
			r.Group(func(r chi.Router) {
				r.Use(handler.GetAuthMiddleware(tokenMaker))
				r.Get("/", roleHandler.ListRoles)
				r.Get("/{id}", roleHandler.GetRoleByID)
			})

			// admin only (write)
			r.Group(func(r chi.Router) {
				r.Use(handler.GetAuthMiddleware(tokenMaker))
				r.Use(handler.RequireRole("admin", svc.User))
				r.Post("/", roleHandler.CreateRole)
				r.Put("/{id}", roleHandler.UpdateRole)
				r.Delete("/{id}", roleHandler.DeleteRole)
			})
		})

	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))

}
