package in

import "context"

// aca van las interfaces de los use cases que despues usas en User por ej create o delete o getById

type UserCase interface {
	CreateUser(ctx context.Context, user User) error
	FindById(ctx context.Context, userId int) (User, error)
	FilterUsers(ctx context.Context, filter UserFilter) ([]User, error)
}
