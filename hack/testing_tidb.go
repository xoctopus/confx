package hack

import (
	"context"
	"testing"

	"github.com/xoctopus/sqlx/pkg/builder"

	"github.com/xoctopus/confx/pkg/confrdb"
	"github.com/xoctopus/confx/pkg/confrdb/option"
	"github.com/xoctopus/confx/pkg/types"
)

func WithTiDB(ctx context.Context, t testing.TB, dsn string, catalogs ...builder.Catalog) (*confrdb.EndpointTiDB, error) {
	Check(t)

	ep := &confrdb.EndpointTiDB{
		Endpoint: types.Endpoint[confrdb.Option[option.TiDB]]{
			Address: dsn,
			Option: confrdb.Option[option.TiDB]{
				AutoMigration: true,
			},
		},
	}
	ep.SetDefault()
	ep.ApplyCatalog("test_tidb", catalogs...)

	err := retrier.Do(func() error {
		return ep.Init(ctx)
	})
	if err != nil {
		return nil, err
	}

	t.Cleanup(func() {
		_ = ep.Close()
	})
	return ep, nil
}
