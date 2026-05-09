package git

import "context"

type RollbackResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func (g *Git) GitRollback(ctx context.Context, userId int, hash string) (*RollbackResult, error) {
	err := g.SVC.Git.Checkout(ctx, userId, hash)
	if err != nil {
		return &RollbackResult{Success: false, Message: "Rollback failed: " + err.Error()}, err
	}
	return &RollbackResult{Success: true, Message: "Rollback success"}, nil
}
