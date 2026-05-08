package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

func CORS(r *ghttp.Request) {
	r.Response.Header().Set("Access-Control-Allow-Origin", "*")
	r.Response.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
	r.Response.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization,X-UID")
	r.Response.Header().Set("Access-Control-Max-Age", "86400")
	r.Response.Header().Set("Access-Control-Expose-Headers", "Content-Length,Content-Disposition")

	if r.Method == "OPTIONS" {
		r.Response.WriteStatus(204)
		r.Exit()
		return
	}

	r.Middleware.Next()
}
