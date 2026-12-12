package httpapi

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/buildcost/api/internal/config"
	"github.com/buildcost/api/internal/store"
)

// withProjectAccess loads the {id} project and checks the caller may use it before the
// handler runs.
//
// Decision: every /projects/{id}/... route goes through this one wrapper.
// Reason: only GET /projects/{id} checked ownership before, so any caller who knew or
// guessed a project id could upload files, confirm items, read reports and invoices,
// or open tickets on another customer's project.
func (s *Server) withProjectAccess(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		proj, err := s.repo.GetProject(r.Context(), r.PathValue("id"))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeProblem(w, http.StatusNotFound, "Project Not Found", "no project exists for supplied id")
				return
			}
			writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
			return
		}
		if !s.enforceProjectOwnership(w, r, proj) {
			return
		}
		next(w, r)
	}
}

// withRevisionAccess does the same for /revisions/{id}/... routes by resolving the revision's project.
func (s *Server) withRevisionAccess(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rev, err := s.repo.GetRevision(r.Context(), r.PathValue("id"))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeProblem(w, http.StatusNotFound, "Revision Not Found", "no revision exists for supplied id")
				return
			}
			writeProblem(w, http.StatusInternalServerError, "Internal Error", err.Error())
			return
		}
		proj, err := s.repo.GetProject(r.Context(), rev.ProjectID)
		if err != nil {
			writeProblem(w, http.StatusNotFound, "Project Not Found", "revision has no project")
			return
		}
		if !s.enforceProjectOwnership(w, r, proj) {
			return
		}
		next(w, r)
	}
}

// requireSignInInProduction makes customers sign in before they create or list projects.
// Reason: an anonymous project has no owner, so anyone holding its id can use it.
// Development keeps anonymous projects so the local flow and tests stay simple.
func (s *Server) requireSignInInProduction(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if config.IsProduction() {
			if _, err := s.authenticateBearer(r); err != nil {
				writeProblem(w, http.StatusUnauthorized, "Sign-In Required", "please sign in to create or view assessments")
				return
			}
		}
		next(w, r)
	}
}

// requireWorker protects the internal worker bridge with a shared key.
//
// Decision: the worker sends X-Worker-Key, compared in constant time with WORKER_API_KEY.
// Reason: these routes hand out customer documents and accept extraction results, and
// they had no authentication at all. In production startup fails without the key.
func (s *Server) requireWorker(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		want := strings.TrimSpace(os.Getenv("WORKER_API_KEY"))
		if want == "" {
			if config.IsProduction() {
				writeProblem(w, http.StatusServiceUnavailable, "Worker Key Missing", "WORKER_API_KEY is not configured")
				return
			}
			next(w, r)
			return
		}
		got := r.Header.Get("X-Worker-Key")
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			writeProblem(w, http.StatusUnauthorized, "Worker Unauthorized", "missing or invalid X-Worker-Key")
			return
		}
		next(w, r)
	}
}

// corsOrigin returns the Access-Control-Allow-Origin value for this request.
// With ALLOWED_ORIGINS set, only listed origins are echoed back; otherwise "*" (dev only,
// production startup refuses an empty list).
func corsOrigin(r *http.Request) string {
	allowed := config.AllowedOrigins()
	if len(allowed) == 0 {
		return "*"
	}
	origin := strings.TrimRight(r.Header.Get("Origin"), "/")
	for _, a := range allowed {
		if a == origin {
			return origin
		}
	}
	return ""
}
