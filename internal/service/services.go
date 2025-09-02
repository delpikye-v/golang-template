package service

import (
	"github.com/delpikye/go-template/internal/lib/job"
	"github.com/delpikye/go-template/internal/repository"
	"github.com/delpikye/go-template/internal/server"
)

type Services struct {
	Auth *AuthService
	Job  *job.JobService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	authService := NewAuthService(s)

	return &Services{
		Job:  s.Job,
		Auth: authService,
	}, nil
}
