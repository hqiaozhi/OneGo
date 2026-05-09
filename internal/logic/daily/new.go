package daily

import "OneGo/internal/service"

type Daily struct {
	SVC *service.Service
}

func New() *Daily {
	return &Daily{
		SVC: service.SVC,
	}
}
