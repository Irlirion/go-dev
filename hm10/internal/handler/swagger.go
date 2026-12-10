package handler

import (
	"net/http"

	"example.com/order-service/docs"
	swaggerFiles "github.com/swaggo/files/v2"
)

var swaggerAssets = http.StripPrefix("/swagger/assets/", http.FileServer(http.FS(swaggerFiles.FS)))

func swaggerSpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(docs.SwaggerJSON)
}

func swaggerUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Order Service API</title>
<link rel="stylesheet" href="/swagger/assets/swagger-ui.css">
</head><body><div id="swagger-ui"></div>
<script src="/swagger/assets/swagger-ui-bundle.js"></script>
<script>SwaggerUIBundle({url:"/swagger/openapi.json",dom_id:"#swagger-ui"});</script>
</body></html>`))
}
