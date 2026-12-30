package identity

import "Noviterra/server/api/dto"

type ForgetPasswordRequest struct {
	ID               string `json:"id" validate:"required,min=6,max=10"`
	Email            string `json:"email" validate:"required,email"`
	VerificationCode string `json:"verification_code" validate:"required,len=6"`
	NewPassword      string `json:"new_password" validate:"required,min=6,max=20"`
	VerifPassowrd    string `json:"verif_password" validate:"required,min=6,max=20"`
}

type LoginByEmailRequest struct {
	Email            string `json:"email" validate:"required,email"`
	VerificationCode string `json:"verification_code" validate:"required,len=6"`
}

type LoginByIDRequest struct {
	ID       string `json:"id" validate:"required,min=6,max=10"`
	Password string `json:"password" validate:"required,min=6,max=20"`
}

type LoginResponse struct {
	Token TokenData `json:"token"`
	Resp  Response  `json:"resp"`
}

type LogoutAllRequest struct {
	Authorization string `header:"Authorization"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refreshToken" validate:"required,max=1024"`
}

type RefreshAccessTokenRequest struct {
	RefreshToken string `json:"refreshToken" validate:"required"`
}

type RefreshAccessTokenResponse struct {
	Token TokenData `json:"token"`
	Resp  Response  `json:"response"`
}

type RegisterRequest struct {
	ID               string `json:"id" validate:"required,min=6,max=10"`
	Password         string `json:"password" validate:"required,min=6,max=20"`
	Email            string `json:"email" validate:"required,email"`
	VerificationCode string `json:"verification_code" validate:"required,len=6"`
	VerifPassword    string `json:"verif_password" validate:"required,min=6,max=20"`
}

type Response = dto.Response

type TokenData struct {
	RefreshToken string `json:"refreshToken"`
	AccessToken  string `json:"accessToken"`
}
