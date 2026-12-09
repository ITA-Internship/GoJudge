package problem

import "context"

type Repository interface {
	ListPublished(ctx context.Context) ([]Problem, error)
}
