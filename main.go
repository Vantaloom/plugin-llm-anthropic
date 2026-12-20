// Binary `vantaloom-plugin-llm-anthropic` is an independent, hot-replaceable LLM protocol plugin
// providing `llm.dialect.anthropic-v1` and `llm.dialect.anthropic-messages`.
package main

import (
	"net/http"

	"vantaloom.dev/plugins/llm-anthropic/service"
	"vantaloom.dev/proto/gen/vantaloom/plugins/model_gateway/v1/model_gatewayv1connect"
	"vantaloom.dev/sdk/go/plugin"
	"vantaloom.dev/sdk/go/transport"
)

func main() {
	plugin.Run("builtin.llm-anthropic", func(_ plugin.RuntimeEnv, _ *plugin.Scope, mux *http.ServeMux) error {
		svc := service.NewHandler(nil)
		path, h := model_gatewayv1connect.NewLlmDialectServiceHandler(svc, transport.DefaultHandlerOptions()...)
		mux.Handle(path, h)
		return nil
	})
}
