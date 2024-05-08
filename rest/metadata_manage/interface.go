package metadata_manage

import "context"

type Driven interface {
	SendLineage(ctx context.Context, data any) error
}
