package api

import (
	"restart-deployment/internal/k8s"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, k8sClient *k8s.Client) {
	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Deployment routes
		deployments := v1.Group("/deployments")
		{
			deployments.GET("", listDeployments(k8sClient))
			deployments.GET("/:namespace", listDeploymentsByNamespace(k8sClient))
			deployments.GET("/:namespace/:name", getDeployment(k8sClient))
			deployments.POST("/:namespace/:name/restart", restartDeployment(k8sClient))
			deployments.PUT("/:namespace/:name/image", updateDeploymentImage(k8sClient))
		}

		// Image routes
		images := v1.Group("/images")
		{
			images.GET("/:namespace/:deployment", getDeploymentImage(k8sClient))
			images.PUT("/:namespace/:deployment", setDeploymentImage(k8sClient))
		}
	}
}
