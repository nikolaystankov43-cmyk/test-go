package committer

import (
	"context"
	"product-catalog-service/internal/commitplan"
)

type Applier interface {
	Apply(ctx context.Context, plan *commitplan.Plan) error
}
