package domain

type Preferences struct {
	UserID int

	PreferredMusic       *string
	PreferredFood        *string
	PreferredHobbies     *string
	PreferredPersonality *string
	PreferredGender      *string
	PreferredAgeRange    *string

	MaxDistanceKM int
}
