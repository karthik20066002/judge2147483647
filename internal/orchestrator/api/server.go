package api

import (
	"net/http"

	"github.com/ComputerSocietyVITC/judge2147483647.git/pkg/store"
)

type Server struct {
	store store.RedisStore
}

func NewServer(s store.RedisStore) *Server {
	return &Server{store: s}
}

func (s *Server) Start(port string) error {
	http.HandleFunc("/exec", s.handleExec)   // 
	http.HandleFunc("/check", s.handleCheck) // 
	return http.ListenAndServe(":"+port, nil)
}
