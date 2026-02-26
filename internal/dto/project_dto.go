package dto

import (
	"time"

	"github.com/google/uuid"
	"portfolio-go/internal/models"
)

type CreateProjectRequest struct {
	Title       string `form:"title" validate:"required,min=2,max=255"`
	Description string `form:"description" validate:"required,min=10"`
	GithubURL   string `form:"github_url" validate:"required,url"`
	ProjectURL  string `form:"project_url" validate:"required,url"`
}

type UpdateProjectRequest struct {
	Title       string `form:"title" validate:"omitempty,min=2,max=255"`
	Description string `form:"description" validate:"omitempty,min=10"`
	GithubURL   string `form:"github_url" validate:"omitempty,url"`
	ProjectURL  string `form:"project_url" validate:"omitempty,url"`
}

type ProjectResponse struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	GithubURL   string    `json:"github_url"`
	ProjectURL  string    `json:"project_url"`
	ImagePath   string    `json:"image_path"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func ToProjectResponse(p *models.Project) ProjectResponse {
	return ProjectResponse{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		GithubURL:   p.GithubURL,
		ProjectURL:  p.ProjectURL,
		ImagePath:   p.ImagePath,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func ToProjectListResponse(projects []models.Project) []ProjectResponse {
	result := make([]ProjectResponse, len(projects))
	for i, p := range projects {
		result[i] = ToProjectResponse(&p)
	}
	return result
}
