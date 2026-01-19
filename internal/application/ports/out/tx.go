package out

import "context"

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

//Implementación MySQL (adapter/out) usa db.BeginTx, commit/rollback.
