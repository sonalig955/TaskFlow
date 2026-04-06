package handlers

import (
	"net/http"
	"strconv"
	models "taskflow/model"
	"taskflow/service"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	
	
	//read body request 
	var task models.Task
    if err := c.ShouldBindJSON(&task); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Invalid request body",
        })
        return
    }

	//call the service 
	err:= h.service.Create(task)
	if err!= nil{
		c.JSON(http.StatusBadRequest, gin.H{
			"error" : err.Error(),
		})
		return 

	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "Task created successfully",
	})
}

func (h *TaskHandler) GetAll(c *gin.Context) {
    // read query params
    page      := c.DefaultQuery("page", "1")
    limit     := c.DefaultQuery("limit", "10")
    priority  := c.DefaultQuery("priority", "")
    sort      := c.DefaultQuery("sort", "desc")
	userID    := c.GetString("user_id")
	role      := c.GetString("role")
	//convert to bool as repo except boolean
	isAdmin := role == string(models.AdminRole)
    // convert string to int
    pageInt,  _ := strconv.Atoi(page)
    limitInt, _ := strconv.Atoi(limit)

    // call service
    tasks, total, err := h.service.GetAll(pageInt, limitInt, priority, sort, userID, isAdmin)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    // calculate total pages
    totalPages := (total + int64(limitInt) - 1) / int64(limitInt)

    c.JSON(http.StatusOK, gin.H{
        "tasks":       tasks,
        "total":       total,
        "page":        pageInt,
        "limit":       limitInt,
        "total_pages": totalPages,
    })
}

func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	// get id from URL path
	id := c.Param("id")

	task, err := h.service.GetById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id := c.Param("id")

	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	err := h.service.UpdateById(id, task)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Task updated successfully",
	})
}

func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id := c.Param("id")

	remainingTasks, err := h.service.Delete(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":         "Task deleted successfully",
		"remaining_tasks": remainingTasks,
	})
}