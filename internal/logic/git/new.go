package git

import "OneGo/internal/service"

type Git struct {
	SVC *service.Service
}

func New() *Git {
	return &Git{
		SVC: service.SVC,
	}
}
