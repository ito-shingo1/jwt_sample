package interfaces

type LoginResponse struct {
	Token string `json:"token"`
}

type MeResponse struct {
	UserID   uint   `json:"userId"`
	Username string `json:"username"`
}

type RegisterResponse struct {
	UserID   uint   `json:"userId"`
	Username string `json:"username"`
}
