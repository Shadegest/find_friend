package graph

import (
	"match-me/backend/internal/service"
)

type Resolver struct {
	UserService           *service.UserService
	AuthService           *service.AuthService
	BioService            *service.BioService
	ProfileService        *service.ProfileService
	PreferencesService    *service.PreferencesService
	RecommendationService *service.RecommendationService
	ConnectionService     *service.ConnectionService
	DismissService        *service.DismissService
	ChatService           *service.ChatService
	AccessService         *service.AccessService
}

func (r *Resolver) Bio() BioResolver                   { return &bioResolver{r} }
func (r *Resolver) Mutation() MutationResolver         { return &mutationResolver{r} }
func (r *Resolver) Profile() ProfileResolver           { return &profileResolver{r} }
func (r *Resolver) Query() QueryResolver               { return &queryResolver{r} }
func (r *Resolver) Subscription() SubscriptionResolver { return &subscriptionResolver{r} }
func (r *Resolver) User() UserResolver                 { return &userResolver{r} }

type bioResolver struct{ *Resolver }
type mutationResolver struct{ *Resolver }
type profileResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
type subscriptionResolver struct{ *Resolver }
type userResolver struct{ *Resolver }
