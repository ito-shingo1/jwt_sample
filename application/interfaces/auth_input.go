package interfaces

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (r LoginRequest) isFilledRequirement() bool {
	return r.Username != "" && r.Password != ""
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (r RegisterRequest) isFilledRequirement() bool {
	return r.Username != "" && r.Password != ""
}
