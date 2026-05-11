package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/mux"

	"match-me/backend/graph"
	"match-me/backend/internal/db"
	"match-me/backend/internal/handler"
	"match-me/backend/internal/middleware"
	"match-me/backend/internal/repository"
	"match-me/backend/internal/seed"
	"match-me/backend/internal/service"

	"github.com/99designs/gqlgen/graphql/playground"
)

func main() {

	database := db.Connect()

	err := db.RunMigrations(database)
	if err != nil {
		log.Fatal(err)
	}

	if os.Getenv("SEED_DATABASE") == "true" {
		log.Println("Running seed...")

		if err := seed.Run(database); err != nil {
			log.Fatal(err)
		}

		log.Println("Seed completed")
	}

	userRepo := repository.NewUserRepository(database)
	profileRepo := repository.NewProfileRepository(database)
	bioRepo := repository.NewBioRepository(database)
	prefRepo := repository.NewPreferencesRepository(database)
	recRepo := repository.NewRecommendationRepository(database)
	connRepo := repository.NewConnectionRepository(database)
	dismissRepo := repository.NewDismissRepository(database)
	chatRepo := repository.NewChatRepository(database)
	msgRepo := repository.NewMessageRepository(database)

	chatService := service.NewChatService(chatRepo, msgRepo, connRepo)
	authService := service.NewAuthService(userRepo)
	profileService := service.NewProfileService(profileRepo)
	bioService := service.NewBioService(bioRepo)
	prefService := service.NewPreferencesService(prefRepo)
	recService := service.NewRecommendationService(recRepo, bioRepo, prefRepo, profileRepo, userRepo)
	accessService := service.NewAccessService(connRepo, recRepo, recService)
	userService := service.NewUserService(userRepo, profileRepo, accessService)
	connService := service.NewConnectionService(connRepo, bioRepo, profileRepo)
	dismissService := service.NewDismissService(dismissRepo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	profileHandler := handler.NewProfileHandler(profileService, accessService)
	bioHandler := handler.NewBioHandler(bioService, accessService)
	preferencesHandler := handler.NewPreferencesHandler(prefService)
	recommendationHandler := handler.NewRecommendationHandler(recService)
	dismissHandler := handler.NewDismissHandler(dismissService)
	connectionHandler := handler.NewConnectionHandler(connService)

	resolver :=
		&graph.Resolver{
			UserService:           userService,
			AuthService:           authService,
			BioService:            bioService,
			ProfileService:        profileService,
			PreferencesService:    prefService,
			RecommendationService: recService,
			ConnectionService:     connService,
			DismissService:        dismissService,
			ChatService:           chatService,
			AccessService:         accessService,
		}

	gqlServer := graph.NewGraphQLServer(resolver)

	r := mux.NewRouter()
	r.Use(recoveryMiddleware)
	r.Use(requestLoggerMiddleware)
	r.Use(corsMiddleware)

	r.Handle("/graphql", middleware.OptionalAuthMiddleware(chatService, gqlServer))

	if len(os.Args) > 1 && os.Args[1] == "dev" {
		r.Handle("/", playground.Handler("GraphQL", "/graphql"))
	}

	r.HandleFunc("/register", authHandler.Register).Methods(http.MethodPost, http.MethodOptions)
	r.HandleFunc("/login", authHandler.Login).Methods(http.MethodPost, http.MethodOptions)

	// Google OAuth
	r.HandleFunc("/auth/google/login", handler.GoogleLoginHandler).Methods(http.MethodGet)
	r.HandleFunc("/auth/google/callback", handler.GoogleCallbackHandler).Methods(http.MethodGet)

	protected := r.PathPrefix("/").Subrouter()
	protected.Use(middleware.RequireAuthMiddleware)

	protected.HandleFunc("/logout", authHandler.Logout).Methods(http.MethodPost, http.MethodOptions)
	protected.HandleFunc("/me", userHandler.Me).Methods(http.MethodGet, http.MethodOptions)
	protected.HandleFunc("/me/profile", profileHandler.GetMe).Methods(http.MethodGet, http.MethodOptions)
	protected.HandleFunc("/me/profile", profileHandler.Create).Methods(http.MethodPost, http.MethodOptions)
	protected.HandleFunc("/me/profile", profileHandler.Update).Methods(http.MethodPut, http.MethodOptions)
	protected.HandleFunc("/me/profile/picture", profileHandler.RemoveProfilePicture).Methods(http.MethodDelete, http.MethodOptions)
	protected.HandleFunc("/me/location", profileHandler.UpdateLocation).Methods(http.MethodPut, http.MethodOptions)
	protected.HandleFunc("/me/bio", bioHandler.GetMe).Methods(http.MethodGet, http.MethodOptions)
	protected.HandleFunc("/me/bio", bioHandler.Create).Methods(http.MethodPost, http.MethodOptions)
	protected.HandleFunc("/me/bio", bioHandler.Update).Methods(http.MethodPut, http.MethodOptions)
	protected.HandleFunc("/me/preferences", preferencesHandler.Create).Methods(http.MethodPost, http.MethodOptions)
	protected.HandleFunc("/me/preferences", preferencesHandler.Create).Methods(http.MethodPut, http.MethodOptions)
	protected.HandleFunc("/me/preferences", preferencesHandler.GetMe).Methods(http.MethodGet, http.MethodOptions)

	protected.HandleFunc("/users/{id}", userHandler.GetByID).Methods(http.MethodGet, http.MethodOptions)
	protected.HandleFunc("/users/{id}/profile", profileHandler.GetByUserID).Methods(http.MethodGet, http.MethodOptions)
	protected.HandleFunc("/users/{id}/bio", bioHandler.GetByUserID).Methods(http.MethodGet, http.MethodOptions)

	protected.HandleFunc("/recommendations", recommendationHandler.Get).Methods(http.MethodGet, http.MethodOptions)
	protected.HandleFunc("/recommendations/{id}/dismiss", dismissHandler.Dismiss).Methods(http.MethodPost, http.MethodDelete, http.MethodOptions)

	protected.HandleFunc("/connections", connectionHandler.GetConnections).Methods(http.MethodGet, http.MethodOptions)
	protected.HandleFunc("/connections/requests", connectionHandler.GetIncomingRequests).Methods(http.MethodGet, http.MethodOptions)
	protected.HandleFunc("/connections/{id}", connectionHandler.SendRequest).Methods(http.MethodPost, http.MethodOptions)
	protected.HandleFunc("/connections/{id}", connectionHandler.Disconnect).Methods(http.MethodDelete, http.MethodOptions)
	protected.HandleFunc("/connections/{id}/accept", connectionHandler.Accept).Methods(http.MethodPost, http.MethodOptions)
	protected.HandleFunc("/connections/{id}/reject", connectionHandler.Reject).Methods(http.MethodPost, http.MethodOptions)

	log.Println("Server running on :8080")

	err = http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}

func corsMiddleware(next http.Handler) http.Handler { //cors handling, cors is needed for frontend to be able to call backend when they are on different origins
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if isAllowedDevOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func recoveryMiddleware(next http.Handler) http.Handler { //recovery middleware to catch panics and return 500 instead of crashing the server, it also logs the panic for debugging
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic handling %s %s: %v", r.Method, r.URL.Path, err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func requestLoggerMiddleware(next http.Handler) http.Handler { //request logger middleware to log all incoming requests
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if strings.ToLower(r.Header.Get("Upgrade")) == "websocket" {
			next.ServeHTTP(w, r)
			return
		}

		recorder := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		if r.URL.Path == "/graphql" {
			return
		}

		log.Printf("%s %s -> %d", r.Method, r.URL.Path, recorder.status)
	})
}

func isAllowedDevOrigin(origin string) bool {
	return strings.HasPrefix(origin, "http://localhost:") ||
		strings.HasPrefix(origin, "http://127.0.0.1:")
}
