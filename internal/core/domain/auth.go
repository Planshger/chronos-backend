package domain

type Auth struct {
	User         User
	AccessToken  string
	RefreshToken string
}

type Refresh struct {
	RefreshToken string
}
