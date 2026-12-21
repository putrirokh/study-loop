package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/putrirokh/study-loop/model"
	"github.com/putrirokh/study-loop/service"
)

type CategoryAPI interface {
	AddCategory(c *gin.Context)
	UpdateCategory(c *gin.Context)
	DeleteCategory(c *gin.Context)
	GetCategoryByID(c *gin.Context)
	GetCategoryList(c *gin.Context)
}

type categoryAPI struct {
	categoryService service.CategoryService
}

func NewCategoryAPI(categoryRepo service.CategoryService) *categoryAPI {
	return &categoryAPI{categoryRepo}
}

// AddCategory creates a category.
//
// @Summary      Add category
// @Description  Creates a category.
// @Tags         categories
// @Accept       json
// @Produce      json
// @Security     session_token
// @Param        body body model.Category true "category data"
// @Success      200 {object} model.SuccessResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /category/add [post]
func (ct *categoryAPI) AddCategory(c *gin.Context) {
	var newCategory model.Category
	if err := c.ShouldBindJSON(&newCategory); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	// The audit trail needs the acting user (see ADR-0006).
	userID, _ := c.Get("id")

	err := ct.categoryService.Store(userID.(int), &newCategory)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse{Message: "add category success"})
}

// UpdateCategory updates a category.
//
// @Summary      Update category
// @Description  Updates a category by ID.
// @Tags         categories
// @Accept       json
// @Produce      json
// @Security     session_token
// @Param        id   path int          true "category ID"
// @Param        body body model.Category true "new category data"
// @Success      200 {object} model.SuccessResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /category/update/{id} [put]
func (ct *categoryAPI) UpdateCategory(c *gin.Context) {
	categoryID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "invalid Category ID"})
		return
	}

	var updatedCategory model.Category
	if err := c.ShouldBindJSON(&updatedCategory); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
		return
	}

	updatedCategory.ID = categoryID
	userID, _ := c.Get("id")
	if err := ct.categoryService.Update(userID.(int), categoryID, updatedCategory); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse{Message: "category update success"})
}

// DeleteCategory deletes a category.
//
// @Summary      Delete category
// @Description  Deletes a category by ID.
// @Tags         categories
// @Produce      json
// @Security     session_token
// @Param        id path int true "category ID"
// @Success      200 {object} model.SuccessResponse
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /category/delete/{id} [delete]
func (ct *categoryAPI) DeleteCategory(c *gin.Context) {
	categoryID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid category ID"})
		return
	}

	userID, _ := c.Get("id")
	if err := ct.categoryService.Delete(userID.(int), categoryID); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse{Message: "category delete success"})
}

// GetCategoryByID returns a category.
//
// @Summary      Get category by ID
// @Description  Returns one category by ID.
// @Tags         categories
// @Produce      json
// @Security     session_token
// @Param        id path int true "category ID"
// @Success      200 {object} model.Category
// @Failure      400 {object} model.ErrorResponse
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /category/get/{id} [get]
func (ct *categoryAPI) GetCategoryByID(c *gin.Context) {
	categoryID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse{Error: "Invalid category ID"})
		return
	}

	category, err := ct.categoryService.GetByID(categoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, category)
}

// GetCategoryList lists all categories.
//
// @Summary      List categories
// @Description  Returns every category.
// @Tags         categories
// @Produce      json
// @Security     session_token
// @Success      200 {array} model.Category
// @Failure      401 {object} model.ErrorResponse
// @Failure      500 {object} model.ErrorResponse
// @Router       /category/list [get]
func (ct *categoryAPI) GetCategoryList(c *gin.Context) {
	categories, err := ct.categoryService.GetList()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, categories)
}
