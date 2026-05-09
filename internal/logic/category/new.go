package category

import "OneGo/internal/service"

type Category struct {
	SVC *service.Service
}

func New() *Category {
	return &Category{
		SVC: service.SVC,
	}
}
