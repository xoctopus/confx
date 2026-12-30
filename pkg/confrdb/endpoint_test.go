package confrdb_test

import (
	"context"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/xoctopus/sqlx/example/enums"
	"github.com/xoctopus/sqlx/pkg/builder"
	"github.com/xoctopus/sqlx/pkg/frag"
	sqltypes "github.com/xoctopus/sqlx/pkg/types"
	. "github.com/xoctopus/x/testx"

	"github.com/xoctopus/confx/hack"
	"github.com/xoctopus/confx/pkg/confrdb"
	"github.com/xoctopus/confx/pkg/confrdb/option"
	"github.com/xoctopus/confx/pkg/confrdb/testdata/models"
	"github.com/xoctopus/confx/pkg/conftls"
	"github.com/xoctopus/confx/pkg/types"
)

type tidbItem struct {
	sqltypes.Random
	Name   string           `db:"f_name,width=64"`
	Status enums.UserStatus `db:"f_status"`
}

func (tidbItem) TableName() string {
	return "t_confx_tidb_item"
}

func (tidbItem) PrimaryKey() []string {
	return []string{"ID"}
}

func TestEndpoint_InitHooks(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	t.Run("Overwriter", func(t *testing.T) {
		ep := &confrdb.EndpointTiDB{
			Endpoint: types.Endpoint[confrdb.Option[option.TiDB]]{
				Address: "tidb://root@127.0.0.1:1/test",
				Option: confrdb.Option[option.TiDB]{
					AdaptorOption: option.TiDB{
						InterpolateParams: false,
					},
				},
			},
		}
		err := ep.Init(ctx)
		Expect(t, err, Failed())
		Expect(t, ep.Option.AdaptorOption.InterpolateParams, BeTrue())
		Expect(t, ep.Endpoint.String(), ContainsSubString("interpolateParams=true"))
	})

	t.Run("TLSConfigPatcher", func(t *testing.T) {
		cert := conftls.X509KeyPair{
			Key: "../conftls/testdata/client.key",
			Crt: "../conftls/testdata/client.crt",
			CA:  "../conftls/testdata/ca.crt",
		}

		t.Run("DefaultFalseFailsPatch", func(t *testing.T) {
			ep := &confrdb.EndpointMySQL{
				Endpoint: types.Endpoint[confrdb.Option[option.MySQL]]{
					Address: "mysql://root@127.0.0.1:1/test",
					Cert:    cert,
				},
			}
			ep.SetDefault()
			err := ep.Init(ctx)
			Expect(t, err, Failed())
			Expect(t, err, ErrorContains("failed to patch tls config for adaptor"))
		})

		t.Run("CustomNameRegistersTLS", func(t *testing.T) {
			const tlsName = "confx_test_tls"
			t.Cleanup(func() {
				mysql.DeregisterTLSConfig(tlsName)
			})
			ep := &confrdb.EndpointMySQL{
				Endpoint: types.Endpoint[confrdb.Option[option.MySQL]]{
					Address: "mysql://root@127.0.0.1:1/test?tls=" + tlsName,
					Cert:    cert,
				},
			}
			ep.SetDefault()
			err := ep.Init(ctx)
			Expect(t, err, Failed())
			Expect(t, err, Not(ErrorContains("failed to patch tls config for adaptor")))
		})
	})
}

func TestEndpoint(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Minute)
	defer cancel()

	t.Run("Reachable", func(t *testing.T) {
		ep, err := hack.WithMySQL(ctx, t, "mysql://root@localhost:13306/test", models.Catalog)
		Expect(t, err, Succeed())
		s := ep.Session()
		Expect(t, s.Name(), Equal("test_db"))
		table := s.T(&models.User{})
		Expect(t, table, NotBeNil[builder.Table]())
		Expect(t, table.TableName(), Equal("t_user"))

		Expect(t, ep.Run(ctx), Succeed())
	})

	t.Run("Unreachable", func(t *testing.T) {
		ep := &confrdb.EndpointMySQL{
			Endpoint: types.Endpoint[confrdb.Option[option.MySQL]]{
				Address: "mysql://root@localhost:3308/test",
			},
		}
		ep.SetDefault()
		Expect(t, ep.Init(ctx), Failed())
	})
}

func TestEndpoint_TiDB(t *testing.T) {
	hack.Check(t)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	t.Run("Reachable", func(t *testing.T) {
		tidbCatalog := builder.NewCatalog()
		tidbCatalog.Add(builder.TFrom(&tidbItem{}))

		ep, err := hack.WithTiDB(ctx, t, "tidb://root@localhost:14000/test_confx", tidbCatalog)
		Expect(t, err, Succeed())

		s := ep.Session()
		t.Cleanup(func() {
			_, _ = s.Exec(ctx, frag.Query("DROP TABLE IF EXISTS t_confx_tidb_item;"))
		})
		Expect(t, s.Name(), Equal("test_tidb"))
		Expect(t, ep.LivenessCheck(ctx).FailureReason(), Succeed())

		table := s.T(&tidbItem{})
		Expect(t, table, NotBeNil[builder.Table]())
		Expect(t, table.TableName(), Equal("t_confx_tidb_item"))

		Expect(t, ep.Run(ctx), Succeed())
		Expect(t, ep.Run(ctx), Succeed())
	})

	t.Run("Unreachable", func(t *testing.T) {
		ep := &confrdb.EndpointTiDB{
			Endpoint: types.Endpoint[confrdb.Option[option.TiDB]]{
				Address: "tidb://root@localhost:14099/test",
			},
		}
		ep.SetDefault()
		Expect(t, ep.Init(ctx), Failed())
	})
}
