package daily

import (
	"OneGo/api/daily"
	dailyLogic "OneGo/internal/logic/daily"
)

type ControllerV1 struct {
	dailyLogic *dailyLogic.Daily
}

func NewV1() daily.IDailyV1 {
	return &ControllerV1{
		dailyLogic: dailyLogic.New(),
	}
}
