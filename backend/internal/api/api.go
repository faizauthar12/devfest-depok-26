package api

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"devfest26/internal/apperr"
	"devfest26/internal/catalog"
	"devfest26/internal/requests"
	"devfest26/internal/services"
)

const maxBody = 1 << 20

type Server struct {
	verifier TokenVerifier
	catalog  *catalog.Catalog
	analyze  services.IAnalyzeService
	looks    services.ILookService
	render   services.IRenderService
}

func NewServer(v TokenVerifier, c *catalog.Catalog, a services.IAnalyzeService, l services.ILookService, r services.IRenderService) *Server {
	return &Server{verifier: v, catalog: c, analyze: a, looks: l, render: r}
}

type route struct {
	pattern string
	auth    routeAuth
	handler func(*Server) http.HandlerFunc
}

// registeredRoutes is the single route table. Every route names its auth class.
var registeredRoutes = []route{
	{"GET /healthz", authPublic, func(*Server) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { RespondOK(w, 200, map[string]string{"status": "Ok"}) }
	}},
	{"GET /api/catalog", authPublic, (*Server).getCatalog},
	{"POST /api/consent", authUser, (*Server).postConsent},
	{"POST /api/analyze", authUser, (*Server).postAnalyze},
	{"POST /api/looks", authUser, (*Server).postLook},
	{"GET /api/looks", authUser, (*Server).getLooks},
	{"GET /api/looks/{id}/image/{kind}", authUser, (*Server).getImage},
	{"POST /api/looks/{id}/render", authUser, (*Server).postRender},
	{"DELETE /api/looks/{id}", authUser, (*Server).deleteLook},
	{"DELETE /api/looks", authUser, (*Server).deleteAll},
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	for _, rt := range registeredRoutes {
		mux.HandleFunc(rt.pattern, guard(rt.auth, s.verifier, rt.handler(s)))
	}
	return recoverer(mux)
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				RespondError(w, r, apperr.NewError(apperr.CodeInternal, "Something Went Wrong", errors.New("panic")))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// readFile reads one multipart file field under the body cap.
func readFile(w http.ResponseWriter, r *http.Request, field string) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody+(64<<10))
	if err := r.ParseMultipartForm(maxBody); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return nil, apperr.NewError(apperr.CodeTooLarge, "Image is too large", err)
		}
		return nil, apperr.NewError(apperr.CodeBadRequest, "invalid form", err)
	}
	f, _, err := r.FormFile(field)
	if err != nil {
		return nil, apperr.NewError(apperr.CodeBadRequest, field+" is required", err)
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxBody+1))
	if err != nil {
		return nil, apperr.NewError(apperr.CodeBadRequest, "invalid file", err)
	}
	if len(b) > maxBody {
		return nil, apperr.NewError(apperr.CodeTooLarge, "Image is too large", nil)
	}
	return b, nil
}

func (s *Server) getCatalog() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		RespondOK(w, 200, s.catalog)
	}
}

func (s *Server) postConsent() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.looks.Consent(r.Context(), uidFrom(r)); err != nil {
			RespondError(w, r, err)
			return
		}
		RespondOK(w, 200, map[string]bool{"ok": true})
	}
}

func (s *Server) postAnalyze() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		img, err := readFile(w, r, "image")
		if err != nil {
			RespondError(w, r, err)
			return
		}
		var m requests.Measure
		if err := decodeJSON(r.FormValue("measure"), &m); err != nil {
			RespondError(w, r, apperr.NewError(apperr.CodeBadRequest, "measure must be JSON", err))
			return
		}
		a, err := s.analyze.Analyze(r.Context(), uidFrom(r), strings.ToLower(r.FormValue("filter")), img, m)
		if err != nil {
			RespondError(w, r, err)
			return
		}
		RespondOK(w, 200, a)
	}
}
