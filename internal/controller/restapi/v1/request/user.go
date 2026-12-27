package request

type Register struct {
	Username string `json:"username" validate:"required,username" example:"johndoe"`
	Email    string `json:"email"    validate:"required,email"         example:"john@example.com"`
	Password string `json:"password" validate:"required,strong_password"         example:"secret123"`
}

type Login struct {
	Email    string `json:"email"    validate:"required,email" example:"john@example.com"`
	Password string `json:"password" validate:"required,password"       example:"secret123"`
}
