package graph

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/gorilla/websocket"

	"match-me/backend/internal/middleware"
)

func NewGraphQLServer(resolver *Resolver) *handler.Server {
	srv := handler.New(NewExecutableSchema(Config{
		Resolvers: resolver,
	}))

	srv.AddTransport(transport.Websocket{
		Upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		KeepAlivePingInterval: 10 * time.Second,
		InitFunc: func(ctx context.Context, initPayload transport.InitPayload) (context.Context, *transport.InitPayload, error) {

			log.Println("=== WS INIT START ===")

			authorization := authorizationFromInitPayload(initPayload)

			if authorization == "" {
				log.Println("❌ NO AUTH PROVIDED")
				return ctx, nil, errors.New("missing auth")
			}

			token, ok := middleware.ParseBearerToken(authorization)

			if !ok {
				log.Println("❌ INVALID BEARER FORMAT")
				return ctx, nil, errors.New("invalid authorization format")
			}

			ctx, err := middleware.ContextWithToken(ctx, token)
			if err != nil {
				log.Println("❌ CONTEXT TOKEN ERROR:", err)
				return ctx, nil, err
			}

			userID, ok := middleware.GetUserID(ctx)
			if ok {
				log.Println("USER ONLINE:", userID)
			}

			log.Println("USER FROM CTX:", userID, ok)

			log.Println("=== WS INIT END ===")

			return ctx, nil, nil
		},
	})

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	return srv
}

func authorizationFromInitPayload(initPayload transport.InitPayload) string {
	if authorization := initPayload.Authorization(); authorization != "" {
		return authorization
	}

	headersValue, ok := initPayload["headers"]
	if !ok {
		return ""
	}

	headers, ok := headersValue.(map[string]any)
	if !ok {
		return ""
	}

	if authorization, ok := headers["Authorization"].(string); ok {
		return authorization
	}
	if authorization, ok := headers["authorization"].(string); ok {
		return authorization
	}

	return ""
}
