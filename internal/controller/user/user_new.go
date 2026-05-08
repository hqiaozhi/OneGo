package user

import (
	userLogic "OneGo/internal/logic/user"
)

type ControllerV1 struct {
	userLogic *userLogic.User
}

func NewV1() *ControllerV1 {
	return &ControllerV1{
		userLogic: userLogic.New(),
	}
}
