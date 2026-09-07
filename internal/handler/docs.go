package handler

import (
	"fmt"
	"net/http"

	"github.com/wisya/jadwal-sholat-api/docs"
)

// ServeOpenAPI mengirimkan file openapi.json.
func ServeOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(docs.OpenAPIJSON)
}

// ServeReDoc melayani halaman HTML dokumentasi interaktif (ReDoc).
func ServeReDoc(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
  <head>
    <title>Dokumentasi API Jadwal Sholat</title>
    <!-- needed for adaptive design -->
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link href="https://fonts.googleapis.com/css?family=Montserrat:300,400,700|Roboto:300,400,700" rel="stylesheet">
    <style>
      body {
        margin: 0;
        padding: 0;
      }
    </style>
  </head>
  <body>
    <redoc spec-url="/api/v1/openapi.json"></redoc>
    <script src="https://cdn.redoc.ly/redoc/latest/bundles/redoc.standalone.js"> </script>
  </body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}
