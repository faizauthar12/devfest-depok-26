package api

import (
	"encoding/json"
	"net/http"

	"devfest26/internal/apperr"
)

func decodeJSON(s string, v any) error { return json.Unmarshal([]byte(s), v) }

func (s *Server) postLook() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		snap, err := readFile(w, r, "snapshot")
		if err != nil {
			RespondError(w, r, err)
			return
		}
		id, err := s.looks.Save(r.Context(), uidFrom(r), r.FormValue("styleId"), r.FormValue("analysis"), snap)
		if err != nil {
			RespondError(w, r, err)
			return
		}
		RespondOK(w, 201, map[string]string{"id": id})
	}
}

func (s *Server) getLooks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l, err := s.looks.List(r.Context(), uidFrom(r))
		if err != nil {
			RespondError(w, r, err)
			return
		}
		RespondOK(w, 200, map[string]any{"looks": l})
	}
}

func (s *Server) getImage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := s.looks.Image(r.Context(), uidFrom(r), r.PathValue("id"), r.PathValue("kind"))
		if err != nil {
			RespondError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, no-store")
		_, _ = w.Write(b)
	}
}

func (s *Server) postRender() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		frame, err := readFile(w, r, "frame")
		if err != nil {
			RespondError(w, r, err)
			return
		}
		left, err := s.render.Render(r.Context(), uidFrom(r), r.PathValue("id"), frame)
		if err != nil {
			RespondError(w, r, err)
			return
		}
		RespondOK(w, 200, map[string]int64{"rendersLeft": left})
	}
}

func (s *Server) deleteLook() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.looks.Delete(r.Context(), uidFrom(r), r.PathValue("id")); err != nil {
			RespondError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Server) deleteAll() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.looks.DeleteAll(r.Context(), uidFrom(r)); err != nil {
			RespondError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

var _ = apperr.CodeBadRequest
