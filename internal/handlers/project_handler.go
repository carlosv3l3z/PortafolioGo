package handlers

import (
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"portfolio-go/internal/dto"
	"portfolio-go/internal/services"
	"portfolio-go/internal/utils"
)

type ProjectHandler struct {
	projectService services.ProjectService
	validate       *validator.Validate
}

func NewProjectHandler(projectService services.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		projectService: projectService,
		validate:       validator.New(),
	}
}

// GetAll godoc
// @Summary      List all projects
// @Description  Get a list of all portfolio projects (public)
// @Tags         Projects
// @Produce      json
// @Success      200  {object}  utils.APIResponse{data=[]dto.ProjectResponse}
// @Failure      500  {object}  utils.APIResponse
// @Router       /projects [get]
func (h *ProjectHandler) GetAll(c *fiber.Ctx) error {
	projects, err := h.projectService.GetAll()
	if err != nil {
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to retrieve projects")
	}
	return utils.SendSuccess(c, fiber.StatusOK, "Projects retrieved successfully", projects)
}

// GetByID godoc
// @Summary      Get project by ID
// @Description  Get a single project by its UUID (public)
// @Tags         Projects
// @Produce      json
// @Param        id   path      string  true  "Project ID (UUID)"
// @Success      200  {object}  utils.APIResponse{data=dto.ProjectResponse}
// @Failure      400  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Router       /projects/{id} [get]
func (h *ProjectHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid project ID format")
	}

	project, err := h.projectService.GetByID(id)
	if err != nil {
		if errors.Is(err, services.ErrProjectNotFound) {
			return utils.SendError(c, fiber.StatusNotFound, err.Error())
		}
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to retrieve project")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Project retrieved successfully", project)
}

// Create godoc
// @Summary      Create a new project
// @Description  Create a portfolio project with an optional image upload
// @Tags         Projects
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        title        formData  string  true   "Project title"
// @Param        description  formData  string  true   "Project description"
// @Param        github_url   formData  string  true   "GitHub repository URL"
// @Param        project_url  formData  string  true   "Live project URL"
// @Param        image        formData  file    false  "Project image (jpg, png, webp, gif)"
// @Success      201  {object}  utils.APIResponse{data=dto.ProjectResponse}
// @Failure      400  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /projects [post]
func (h *ProjectHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, formatValidationErrors(err))
	}

	file, _ := c.FormFile("image")

	project, err := h.projectService.Create(req, file)
	if err != nil {
		if errors.Is(err, services.ErrInvalidFileType) || errors.Is(err, services.ErrFileTooLarge) {
			return utils.SendError(c, fiber.StatusBadRequest, err.Error())
		}
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to create project")
	}

	return utils.SendSuccess(c, fiber.StatusCreated, "Project created successfully", project)
}

// Update godoc
// @Summary      Update a project
// @Description  Update project fields and optionally replace the image
// @Tags         Projects
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        id           path      string  true   "Project ID (UUID)"
// @Param        title        formData  string  false  "Project title"
// @Param        description  formData  string  false  "Project description"
// @Param        github_url   formData  string  false  "GitHub repository URL"
// @Param        project_url  formData  string  false  "Live project URL"
// @Param        image        formData  file    false  "Project image (jpg, png, webp, gif)"
// @Success      200  {object}  utils.APIResponse{data=dto.ProjectResponse}
// @Failure      400  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /projects/{id} [put]
func (h *ProjectHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid project ID format")
	}

	var req dto.UpdateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid request body")
	}

	if err := h.validate.Struct(&req); err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, formatValidationErrors(err))
	}

	file, _ := c.FormFile("image")

	project, err := h.projectService.Update(id, req, file)
	if err != nil {
		if errors.Is(err, services.ErrProjectNotFound) {
			return utils.SendError(c, fiber.StatusNotFound, err.Error())
		}
		if errors.Is(err, services.ErrInvalidFileType) || errors.Is(err, services.ErrFileTooLarge) {
			return utils.SendError(c, fiber.StatusBadRequest, err.Error())
		}
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to update project")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Project updated successfully", project)
}

// Delete godoc
// @Summary      Delete a project
// @Description  Soft-delete a project and remove its image from disk
// @Tags         Projects
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Project ID (UUID)"
// @Success      200  {object}  utils.APIResponse
// @Failure      400  {object}  utils.APIResponse
// @Failure      401  {object}  utils.APIResponse
// @Failure      404  {object}  utils.APIResponse
// @Failure      500  {object}  utils.APIResponse
// @Router       /projects/{id} [delete]
func (h *ProjectHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.SendError(c, fiber.StatusBadRequest, "Invalid project ID format")
	}

	if err := h.projectService.Delete(id); err != nil {
		if errors.Is(err, services.ErrProjectNotFound) {
			return utils.SendError(c, fiber.StatusNotFound, err.Error())
		}
		return utils.SendError(c, fiber.StatusInternalServerError, "Failed to delete project")
	}

	return utils.SendSuccess(c, fiber.StatusOK, "Project deleted successfully", nil)
}
