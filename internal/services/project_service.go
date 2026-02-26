package services

import (
	"errors"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"portfolio-go/internal/config"
	"portfolio-go/internal/dto"
	"portfolio-go/internal/models"
	"portfolio-go/internal/repositories"
)

var (
	ErrProjectNotFound  = errors.New("project not found")
	ErrInvalidFileType  = errors.New("invalid file type: only jpg, jpeg, png, webp and gif are allowed")
	ErrFileTooLarge     = errors.New("file exceeds maximum allowed size")
)

type ProjectService interface {
	GetAll() ([]dto.ProjectResponse, error)
	GetByID(id uuid.UUID) (*dto.ProjectResponse, error)
	Create(req dto.CreateProjectRequest, file *multipart.FileHeader) (*dto.ProjectResponse, error)
	Update(id uuid.UUID, req dto.UpdateProjectRequest, file *multipart.FileHeader) (*dto.ProjectResponse, error)
	Delete(id uuid.UUID) error
}

type projectService struct {
	projectRepo repositories.ProjectRepository
	uploadCfg   config.UploadConfig
}

func NewProjectService(projectRepo repositories.ProjectRepository, uploadCfg config.UploadConfig) ProjectService {
	return &projectService{
		projectRepo: projectRepo,
		uploadCfg:   uploadCfg,
	}
}

func (s *projectService) GetAll() ([]dto.ProjectResponse, error) {
	projects, err := s.projectRepo.FindAll()
	if err != nil {
		return nil, err
	}
	return dto.ToProjectListResponse(projects), nil
}

func (s *projectService) GetByID(id uuid.UUID) (*dto.ProjectResponse, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}
	resp := dto.ToProjectResponse(project)
	return &resp, nil
}

func (s *projectService) Create(req dto.CreateProjectRequest, file *multipart.FileHeader) (*dto.ProjectResponse, error) {
	project := &models.Project{
		Title:       req.Title,
		Description: req.Description,
		GithubURL:   req.GithubURL,
		ProjectURL:  req.ProjectURL,
	}

	if file != nil {
		imagePath, err := s.saveFile(file)
		if err != nil {
			return nil, err
		}
		project.ImagePath = imagePath
	}

	if err := s.projectRepo.Create(project); err != nil {
		return nil, err
	}

	resp := dto.ToProjectResponse(project)
	return &resp, nil
}

func (s *projectService) Update(id uuid.UUID, req dto.UpdateProjectRequest, file *multipart.FileHeader) (*dto.ProjectResponse, error) {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, err
	}

	if req.Title != "" {
		project.Title = req.Title
	}
	if req.Description != "" {
		project.Description = req.Description
	}
	if req.GithubURL != "" {
		project.GithubURL = req.GithubURL
	}
	if req.ProjectURL != "" {
		project.ProjectURL = req.ProjectURL
	}

	if file != nil {
		if project.ImagePath != "" {
			_ = os.Remove(project.ImagePath)
		}
		imagePath, err := s.saveFile(file)
		if err != nil {
			return nil, err
		}
		project.ImagePath = imagePath
	}

	if err := s.projectRepo.Update(project); err != nil {
		return nil, err
	}

	resp := dto.ToProjectResponse(project)
	return &resp, nil
}

func (s *projectService) Delete(id uuid.UUID) error {
	project, err := s.projectRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProjectNotFound
		}
		return err
	}

	if project.ImagePath != "" {
		_ = os.Remove(project.ImagePath)
	}

	return s.projectRepo.Delete(id)
}

var allowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".gif":  true,
}

func (s *projectService) saveFile(file *multipart.FileHeader) (string, error) {
	maxBytes := int64(s.uploadCfg.MaxSizeMB) * 1024 * 1024
	if file.Size > maxBytes {
		return "", ErrFileTooLarge
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExtensions[ext] {
		return "", ErrInvalidFileType
	}

	if err := os.MkdirAll(s.uploadCfg.Path, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %w", err)
	}

	filename := uuid.New().String() + ext
	savePath := filepath.Join(s.uploadCfg.Path, filename)

	src, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(savePath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()

	buf := make([]byte, 32*1024)
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			if _, writeErr := dst.Write(buf[:n]); writeErr != nil {
				return "", fmt.Errorf("failed to write file: %w", writeErr)
			}
		}
		if readErr != nil {
			break
		}
	}

	return savePath, nil
}
