package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"cssd-evacuate/internal/output"
	"cssd-evacuate/internal/scheduler"
)

// Server represents the REST API server
type Server struct {
	engine     *gin.Engine
	solver     *scheduler.Solver
	pusher     *output.WeComPusher
	httpServer *http.Server
}

// NewServer creates a new API server
func NewServer(solver *scheduler.Solver, pusher *output.WeComPusher) *Server {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()

	server := &Server{
		engine: engine,
		solver: solver,
		pusher: pusher,
	}

	server.setupRoutes()
	return server
}

// setupRoutes configures the API routes
func (s *Server) setupRoutes() {
	// Middleware
	s.engine.Use(gin.Recovery())
	s.engine.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		SkipPaths: []string{"/health"},
	}))

	// Health endpoints
	s.engine.GET("/health", s.handleHealth)
	s.engine.GET("/ready", s.handleReady)

	// Emergency evacuation
	s.engine.POST("/emergency/evacuate", s.handleEvacuate)

	// Query endpoints
	s.engine.GET("/operations/:id", s.handleGetOperation)
	s.engine.GET("/packages/:id", s.handleGetPackage)
	s.engine.GET("/rooms", s.handleGetRooms)
}

// handleHealth handles health check requests
func (s *Server) handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// handleReady handles readiness check requests
func (s *Server) handleReady(c *gin.Context) {
	ready := true
	details := make(map[string]string)

	// Check solver
	if s.solver == nil {
		ready = false
		details["solver"] = "not initialized"
	} else {
		details["solver"] = "ready"
	}

	// Check pusher
	if s.pusher != nil && s.pusher.IsConfigured() {
		details["wecom"] = "configured"
	} else {
		details["wecom"] = "not configured (push will be skipped)"
	}

	status := "ready"
	if !ready {
		status = "not ready"
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  status,
		"details": details,
	})
}

// EvacuateRequest represents an emergency evacuation request
type EvacuateRequest struct {
	OperationID     string `json:"operation_id" binding:"required"`
	PackageID       string `json:"package_id" binding:"required"`
	MaxDelayMinutes int    `json:"max_delay_minutes"`
}

// EvacuateResponse represents an emergency evacuation response
type EvacuateResponse struct {
	Success       bool   `json:"success"`
	Message       string `json:"message"`
	RouteMap      string `json:"route_map"`
	Card          string `json:"card"`
	ExecutionTime int64  `json:"execution_time_ms"`
}

// handleEvacuate handles emergency evacuation requests
func (s *Server) handleEvacuate(c *gin.Context) {
	var req EvacuateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "invalid request: " + err.Error(),
		})
		return
	}

	// Create mock data for demonstration
	packages := map[string]*scheduler.SterilizationPackage{
		req.PackageID: {
			ID:           req.PackageID,
			Type:         "高温高压",
			SterilizedAt: time.Now().Add(-1 * time.Hour),
			AvailableAt:  time.Now().Add(10 * time.Minute),
			RoomID:       "OR-01",
			Status:       "available",
		},
	}

	operations := []scheduler.Operation{
		{
			ID:                req.OperationID,
			SterilizationID:   req.PackageID,
			DoctorID:          "DR-001",
			RoomID:            "OR-01",
			ScheduledStart:    time.Now().Add(-30 * time.Minute),
			EstimatedDuration: 120,
			IsCancelled:       true,
			CancelledAt:       time.Now().Add(-25 * time.Minute),
		},
	}

	// Solve the scheduling problem
	result, err := s.solver.Solve(operations, packages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "solver error: " + err.Error(),
		})
		return
	}

	// Generate route map
	var routeMapStr string
	if result.Success {
		rm := output.GenerateFromSolution(result, packages)
		routeMapStr = rm.GenerateASCII()
	} else {
		routeMapStr = "无法找到满足所有约束的调度方案"
	}

	// Generate printable card
	suggestedTime := time.Now().Add(15 * time.Minute)
	card := output.GenerateCardFromSolution(result, suggestedTime)
	cardStr := card.GenerateText()

	response := EvacuateResponse{
		Success:       result.Success,
		Message:       result.Message,
		RouteMap:      routeMapStr,
		Card:          cardStr,
		ExecutionTime: result.ExecutionTime,
	}

	c.JSON(http.StatusOK, response)
}

// handleGetOperation handles get operation by ID requests
func (s *Server) handleGetOperation(c *gin.Context) {
	id := c.Param("id")

	// Mock operation data
	op := scheduler.Operation{
		ID:                id,
		SterilizationID:   "PKG-001",
		DoctorID:          "DR-001",
		RoomID:            "OR-01",
		ScheduledStart:    time.Now().Add(1 * time.Hour),
		EstimatedDuration: 120,
		IsCancelled:       false,
	}

	c.JSON(http.StatusOK, gin.H{
		"operation": op,
	})
}

// handleGetPackage handles get package by ID requests
func (s *Server) handleGetPackage(c *gin.Context) {
	id := c.Param("id")

	// Mock package data
	pkg := scheduler.SterilizationPackage{
		ID:           id,
		Type:         "高温高压",
		SterilizedAt: time.Now().Add(-1 * time.Hour),
		AvailableAt:  time.Now().Add(10 * time.Minute),
		RoomID:       "OR-01",
		Status:       "available",
	}

	c.JSON(http.StatusOK, gin.H{
		"package": pkg,
	})
}

// handleGetRooms handles get all rooms requests
func (s *Server) handleGetRooms(c *gin.Context) {
	rooms := []scheduler.OperatingRoom{
		{ID: "OR-01", Name: "手术室1", Status: "available"},
		{ID: "OR-02", Name: "手术室2", Status: "occupied"},
		{ID: "OR-03", Name: "手术室3", Status: "available"},
		{ID: "OR-04", Name: "手术室4", Status: "maintenance"},
		{ID: "OR-05", Name: "手术室5", Status: "available"},
	}

	c.JSON(http.StatusOK, gin.H{
		"rooms": rooms,
	})
}

// Start starts the API server
func (s *Server) Start(addr string) error {
	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: s.engine,
	}

	log.Printf("API server starting on %s", addr)
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() error {
	if s.httpServer != nil {
		return s.httpServer.Close()
	}
	return nil
}

// WriteJSON writes JSON response
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}