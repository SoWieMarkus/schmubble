package authentication

type loginRequestBody struct {
	Username string `json:"username" validate:"required,min=2,max=32"`
	Password string `json:"password" validate:"required,max=256"`
}

type registerRequestBody struct {
	Username string `json:"username" validate:"required,min=2,max=32"`
	Password string `json:"password" validate:"required,min=8,max=256,password"`
}

type tokenResponse struct {
	Token string `json:"token"`
}
