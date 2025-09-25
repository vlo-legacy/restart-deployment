package api

import (
	"net/http"

	"restart-deployment/internal/k8s"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

type ImageUpdateRequest struct {
	Image string `json:"image" binding:"required"`
}

type RestartResponse struct {
	Message    string `json:"message"`
	Deployment string `json:"deployment"`
	Namespace  string `json:"namespace"`
}

// listDeployments returns all deployments across all namespaces
func listDeployments(client *k8s.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		deployments, err := client.GetDeployments(c.Request.Context(), "")
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "failed_to_list_deployments",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"deployments": deployments,
			"count":       len(deployments),
		})
	}
}

// listDeploymentsByNamespace returns all deployments in a specific namespace
func listDeploymentsByNamespace(client *k8s.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		namespace := c.Param("namespace")

		deployments, err := client.GetDeployments(c.Request.Context(), namespace)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "failed_to_list_deployments",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"deployments": deployments,
			"namespace":   namespace,
			"count":       len(deployments),
		})
	}
}

// getDeployment returns a specific deployment
func getDeployment(client *k8s.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		namespace := c.Param("namespace")
		name := c.Param("name")

		deployment, err := client.GetDeployment(c.Request.Context(), namespace, name)
		if err != nil {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "deployment_not_found",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, deployment)
	}
}

// restartDeployment restarts a deployment, optionally with a new image
func restartDeployment(client *k8s.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		namespace := c.Param("namespace")
		name := c.Param("name")

		var req k8s.RestartRequest
		req.Namespace = namespace
		req.Deployment = name

		// Check if image is provided in request body
		var imageReq ImageUpdateRequest
		if err := c.ShouldBindJSON(&imageReq); err == nil && imageReq.Image != "" {
			req.Image = imageReq.Image
		}

		err := client.RestartDeployment(c.Request.Context(), req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "failed_to_restart_deployment",
				Message: err.Error(),
			})
			return
		}

		response := RestartResponse{
			Message:    "Deployment restart initiated successfully",
			Deployment: name,
			Namespace:  namespace,
		}

		c.JSON(http.StatusOK, response)
	}
}

// updateDeploymentImage updates the image of a deployment
func updateDeploymentImage(client *k8s.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		namespace := c.Param("namespace")
		name := c.Param("name")

		var req ImageUpdateRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_request",
				Message: err.Error(),
			})
			return
		}

		err := client.UpdateDeploymentImage(c.Request.Context(), namespace, name, req.Image)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "failed_to_update_image",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":    "Image updated successfully",
			"deployment": name,
			"namespace":  namespace,
			"image":      req.Image,
		})
	}
}

// getDeploymentImage returns the current image of a deployment
func getDeploymentImage(client *k8s.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		namespace := c.Param("namespace")
		deployment := c.Param("deployment")

		info, err := client.GetDeployment(c.Request.Context(), namespace, deployment)
		if err != nil {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "deployment_not_found",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"deployment": deployment,
			"namespace":  namespace,
			"image":      info.Image,
		})
	}
}

// setDeploymentImage sets the image of a deployment
func setDeploymentImage(client *k8s.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		namespace := c.Param("namespace")
		deployment := c.Param("deployment")

		var req ImageUpdateRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "invalid_request",
				Message: err.Error(),
			})
			return
		}

		err := client.UpdateDeploymentImage(c.Request.Context(), namespace, deployment, req.Image)
		if err != nil {
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "failed_to_set_image",
				Message: err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":    "Image set successfully",
			"deployment": deployment,
			"namespace":  namespace,
			"image":      req.Image,
		})
	}
}
