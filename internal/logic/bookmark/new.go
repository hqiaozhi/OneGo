package bookmark

import "OneGo/internal/service"

type Bookmark struct {
	SVC *service.Service
}

func New() *Bookmark {
	return &Bookmark{
		SVC: service.SVC,
	}
}
