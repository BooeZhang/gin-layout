package httpserver

import (
	"github.com/gin-gonic/gin"

	"gin-layout/internal/contract/auth"
	"gin-layout/internal/contract/policy"
	"gin-layout/internal/contract/transport"
)

type Group struct {
	rg     *gin.RouterGroup
	tokens auth.Manager
	policy policy.Manager
}

func NewGroup(engine *gin.Engine, tokens auth.Manager, policies policy.Manager) *Group {
	return &Group{rg: &engine.RouterGroup, tokens: tokens, policy: policies}
}

func (g *Group) Group(prefix string, opts ...transport.Option) transport.Router {
	return &Group{
		rg:     g.rg.Group(prefix, g.middleware(opts)...),
		tokens: g.tokens,
		policy: g.policy,
	}
}

func (g *Group) GET(path string, h transport.Handler, opts ...transport.Option) {
	g.handle("GET", path, h, opts...)
}
func (g *Group) POST(path string, h transport.Handler, opts ...transport.Option) {
	g.handle("POST", path, h, opts...)
}
func (g *Group) PUT(path string, h transport.Handler, opts ...transport.Option) {
	g.handle("PUT", path, h, opts...)
}
func (g *Group) PATCH(path string, h transport.Handler, opts ...transport.Option) {
	g.handle("PATCH", path, h, opts...)
}
func (g *Group) DELETE(path string, h transport.Handler, opts ...transport.Option) {
	g.handle("DELETE", path, h, opts...)
}

func (g *Group) handle(method, path string, h transport.Handler, opts ...transport.Option) {
	handlers := g.middleware(opts)
	handlers = append(handlers, toGin(h))
	g.rg.Handle(method, path, handlers...)
}

func (g *Group) middleware(opts []transport.Option) []gin.HandlerFunc {
	out := make([]gin.HandlerFunc, 0, len(opts))
	for _, opt := range opts {
		switch opt.Kind() {
		case transport.OptionAuth:
			out = append(out, authMiddleware(g.tokens))
		case transport.OptionPermit:
			out = append(out, requireMiddleware(g.policy, opt.Permission()))
		}
	}
	return out
}
