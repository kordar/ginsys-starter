package ginsysstarterfx

import (
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kordar/ginsys"
	"go.uber.org/fx"
)

func TestModule_BuildsWithoutOptionalGroups(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	var server *ginsys.GinServer
	app := fx.New(
		Module(ModuleConfig{AutoStart: false}),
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
}

func TestModule_BuildsGinServerAndRoutes(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	var server *ginsys.GinServer
	app := fx.New(
		Module(ModuleConfig{AutoStart: false}),
		ProvideRouterGroup(func(r *gin.Engine) {
			r.GET("/ping", func(c *gin.Context) {
				c.Status(http.StatusOK)
			})
		}),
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

	routes := server.R().Routes()
	for _, route := range routes {
		if route.Method == http.MethodGet && route.Path == "/ping" {
			return
		}
	}

	t.Fatalf("route /ping not found")
}

func TestModule_BuildsWithI18nEnabledWithoutTranslations(t *testing.T) {
	previous := I18nEnabled
	I18nEnabled = true
	t.Cleanup(func() {
		I18nEnabled = previous
	})

	gin.SetMode(gin.TestMode)

	app := fx.New(
		Module(ModuleConfig{AutoStart: false}),
	)

	if err := app.Start(context.Background()); err != nil {
		t.Fatalf("start app failed: %v", err)
	}
	t.Cleanup(func() {
		_ = app.Stop(context.Background())
	})
}

func TestResolveAddress_PrefersOverride(t *testing.T) {
	t.Parallel()

	addr := resolveAddress(ModuleConfig{
		Host: "127.0.0.1",
		Port: "8082",
	})

	if addr != "127.0.0.1:8082" {
		t.Fatalf("unexpected addr: %s", addr)
	}
}
