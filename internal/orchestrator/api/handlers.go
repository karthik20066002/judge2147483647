package api

import "net/http"

func (s *Server) handleExec(w http.ResponseWriter, r *http.Request) {
	// TODO: Parse body, Validate, store.SaveJob, store.EnqueueJob
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	// TODO: store.GetJob, return JSON
}
