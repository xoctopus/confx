package confrdb_test

import (
	"testing"

	. "github.com/xoctopus/x/testx"
	"github.com/xoctopus/x/textx"

	"github.com/xoctopus/confx/pkg/confrdb"
	"github.com/xoctopus/confx/pkg/confrdb/option"
)

func TestOption(t *testing.T) {
	o1 := &confrdb.Option[option.MySQL]{}
	o1.SetDefault()
	uv1, err := textx.MarshalURL(o1)
	Expect(t, err, Succeed())

	mo := &option.MySQL{}
	mo.SetDefault()
	uv2, err := textx.MarshalURL(mo)
	Expect(t, err, Succeed())

	Expect(t, uv1.Encode(), Equal(uv2.Encode()))
	Expect(t, uv1.Has("clientFoundRows"), BeFalse())
	Expect(t, uv1.Has("interpolateParams"), BeFalse())
	Expect(t, uv1.Get("loc"), Equal("Asia/Shanghai"))

	t.Run("TiDB", func(t *testing.T) {
		to1 := &confrdb.Option[option.TiDB]{}
		to1.SetDefault()
		tuv1, err := textx.MarshalURL(to1)
		Expect(t, err, Succeed())

		to := &option.TiDB{}
		to.SetDefault()
		tuv2, err := textx.MarshalURL(to)
		Expect(t, err, Succeed())

		Expect(t, tuv1.Encode(), Equal(tuv2.Encode()))
		Expect(t, tuv1.Has("clientFoundRows"), BeFalse())
		Expect(t, tuv1.Has("interpolateParams"), BeFalse())
		Expect(t, tuv1.Get("loc"), Equal("Asia/Shanghai"))
	})
}
