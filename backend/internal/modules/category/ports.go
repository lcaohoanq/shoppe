package category

import "context"

type Repository interface {
	Categories(context.Context) (List, error)
}
