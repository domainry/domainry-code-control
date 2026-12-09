package httpservice

import (
	"errors"
	"net/http"

	"github.com/domainry/praxis-control/internal/httpapi/browseridentity"
	conversationhttp "github.com/domainry/praxis-control/internal/httpapi/conversation"
	"github.com/domainry/praxis-control/internal/httpapi/frontendmodule"
	runtimehttp "github.com/domainry/praxis-control/internal/httpapi/runtimecontrol"
)

func NewRouter(management http.Handler, nodes http.Handler, conversations http.Handler, frontend http.Handler, browserAuth ...http.Handler) (http.Handler, error) {
	if management == nil || nodes == nil || conversations == nil || frontend == nil || len(browserAuth) > 1 || len(browserAuth) == 1 && browserAuth[0] == nil {
		return nil, errors.New("Control HTTP routes are required")
	}
	mux := http.NewServeMux()
	mux.Handle(runtimehttp.ManagementBasePath+"/", management)
	mux.Handle(runtimehttp.NodeBasePath+"/", nodes)
	mux.Handle(conversationhttp.BasePath+"/", conversations)
	mux.Handle(frontendmodule.ModuleBasePath+"/", frontend)
	if len(browserAuth) == 1 {
		mux.Handle(browseridentity.BasePath+"/", browserAuth[0])
	}
	mux.HandleFunc("/", func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Cache-Control", "no-store")
		response.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		response.Header().Set("Referrer-Policy", "no-referrer")
		response.Header().Set("X-Content-Type-Options", "nosniff")
		response.Header().Set("X-Frame-Options", "DENY")
		http.NotFound(response, request)
	})
	return mux, nil
}
