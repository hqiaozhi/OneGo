package auth

import "OneGo/internal/service"

type Auth struct {
	SVC *service.Service
}

func New() *Auth {
	return &Auth{
		SVC: service.SVC,
	}
}
