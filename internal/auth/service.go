package auth

type Service struct {
	Store  *Store
	Tokens *TokenManager
}

func NewService(store *Store, tokens *TokenManager) *Service {
	return &Service{
		Store:  store,
		Tokens: tokens,
	}
}
