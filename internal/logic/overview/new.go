package overview

import "OneGo/internal/service"

type Overview struct {
	SVC *service.Service
}

func New() *Overview {
	return &Overview{
		SVC: service.SVC,
	}
}
