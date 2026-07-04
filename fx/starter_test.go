package ginsysstarterfx

import (
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kordar/ginsys"
	gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
	"go.uber.org/fx"
)

type starterTestModule struct {
	name   string
	loads  *[]string
	option fx.Option
}

func (m starterTestModule) Name() string {
	return m.name
}

func (m starterTestModule) Load(data any) []fx.Option {
	*m.loads = append(*m.loads, m.name)
	if m.option == nil {
		return nil
	}
	return []fx.Option{m.option}
}

func TestResolveStarterOptions_LoadsRequiredModules(t *testing.T) {
	t.Parallel()

	t.Cleanup(DestroyStarter)

	var loads []string
	options := resolveStarterOptions(
		map[string]any{
			"router": map[string]string{"enabled": "true"},
		},
		[]gocfgmodulefx.GoCfgModule{
			starterTestModule{name: "router", loads: &loads, option: fx.Options()},
			starterTestModule{name: "required", loads: &loads, option: fx.Options()},
		},
		[]string{"required"},
		nil,
	)

	if len(options) != 2 {
		t.Fatalf("unexpected options count: %d", len(options))
	}

	if len(loads) != 2 || loads[0] != "router" || loads[1] != "required" {
		t.Fatalf("unexpected load order: %v", loads)
	}
}

func TestNewAppWithStarter_AppliesStarterOptions(t *testing.T) {
	t.Parallel()

	t.Cleanup(DestroyStarter)
	gin.SetMode(gin.TestMode)

	var server *ginsys.GinServer
	app := NewAppWithStarter(
		AppConfig{
			ConfigDir: "",
			AutoStart: false,
		},
		[]gocfgmodulefx.GoCfgModule{
			starterTestModule{
				name:  "router",
				loads: new([]string),
				option: ProvideRouterGroup(func(r *gin.Engine) {
					r.GET("/starter", func(c *gin.Context) {
						c.Status(http.StatusNoContent)
					})
				}),
			},
		},
		[]string{"router"},
		nil,
		fx.Populate(&server),
	)

	if err := app.Start(context.Background()); err != nil {
		t.Fatalf("start app failed: %v", err)
	}
	t.Cleanup(func() {
		_ = app.Stop(context.Background())
	})

	if server == nil {
		t.Fatalf("server should not be nil")
	}

	for _, route := range server.R().Routes() {
		if route.Method == http.MethodGet && route.Path == "/starter" {
			return
		}
	}

	t.Fatalf("route /starter not found")
}
