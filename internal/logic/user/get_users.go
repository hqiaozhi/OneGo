package user

import (
	"context"

	"OneGo/internal/dao"
	"OneGo/internal/model/entity"
)

type ListResult struct {
	List  []UserItem
	Total int
	Page  int
}

type UserItem struct {
	Id        uint64 `dc:"用户ID"`
	Username  string `dc:"用户名"`
	Nickname  string `dc:"昵称"`
	Email     string `dc:"邮箱"`
	IsAdmin   bool   `dc:"是否管理员"`
	CreatedAt string `dc:"创建时间"`
}

func (u *User) GetUsers(ctx context.Context, page, pageSize int, keyword string) (*ListResult, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	model := dao.Users.Ctx(ctx)
	if keyword != "" {
		model = model.WhereOr(dao.Users.Columns().Username+" LIKE ?", "%"+keyword+"%").
			WhereOr(dao.Users.Columns().Nickname+" LIKE ?", "%"+keyword+"%")
	}

	total, err := model.Count()
	if err != nil {
		return nil, err
	}

	offset := (page - 1) * pageSize
	var users []entity.Users
	err = model.Fields("*").OrderDesc(dao.Users.Columns().CreatedAt).Limit(pageSize, offset).Scan(&users)
	if err != nil {
		return nil, err
	}

	list := make([]UserItem, len(users))
	for i := 0; i < len(users); i++ {
		list[i] = UserItem{
			Id:        uint64(users[i].Id),
			Username:  users[i].Username,
			Nickname:  users[i].Nickname,
			Email:     users[i].Email,
			IsAdmin:   users[i].IsAdmin == 1,
			CreatedAt: users[i].CreatedAt.Format("Y-m-d H:i:s"),
		}
	}

	return &ListResult{
		List:  list,
		Total: total,
		Page:  page,
	}, nil
}
