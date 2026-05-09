package graph

import (
	"context"
	"match-me/backend/graph/model"
	"match-me/backend/internal/domain"
)

// PreferenceOptions is the resolver for the preferenceOptions field.
func (r *queryResolver) PreferenceOptions(ctx context.Context) (*model.PreferenceOptions, error) {
	return &model.PreferenceOptions{
		Music:       toPreferenceOptions(domain.MusicOptions),
		Food:        toPreferenceOptions(domain.FoodOptions),
		Hobbies:     toPreferenceOptions(domain.HobbiesOptions),
		Personality: toPreferenceOptions(domain.PersonalityOptions),
		Gender:      toPreferenceOptions(domain.GenderOptions),
	}, nil
}

func toPreferenceOptions(options []string) []*model.PreferenceOption {
	result := make([]*model.PreferenceOption, len(options))
	for i, opt := range options {
		// Capitalize first letter for display
		label := capitalizeFirst(opt)
		result[i] = &model.PreferenceOption{
			Label: label,
			Value: opt,
		}
	}
	return result
}

func capitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	return string(s[0]-32) + s[1:]
}
