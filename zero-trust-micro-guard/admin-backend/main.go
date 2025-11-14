package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type TrafficLog struct {
	Timestamp   time.Time `json:"timestamp"`
	Service     string    `json:"service"`
	Method      string    `json:"method"`
	Path        string    `json:"path"`
	SourceIP    string    `json:"source_ip"`
	Authorized  bool      `json:"authorized"`
	Anomaly     bool      `json:"anomaly"`
	Description string    `json:"description"`
}

type ServiceStatus struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	LastCheck time.Time `json:"last_check"`
}

var (
	trafficLogs   []TrafficLog
	logsMutex     sync.RWMutex
	clients       = make(map[*websocket.Conn]bool)
	clientsMutex  sync.RWMutex
	upgrader      = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
	serviceStatus []ServiceStatus
	statusMutex   sync.RWMutex
)

func init() {
	serviceStatus = []ServiceStatus{
		{Name: "user-service", Status: "unknown", LastCheck: time.Now()},
		{Name: "order-service", Status: "unknown", LastCheck: time.Now()},
		{Name: "payment-service", Status: "unknown", LastCheck: time.Now()},
	}

	// Start health check routine
	go healthCheckRoutine()
}

func healthCheckRoutine() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	services := map[string]string{
		"user-service":    "http://localhost:8081/health",
		"order-service":   "http://localhost:8082/health",
		"payment-service": "http://localhost:8083/health",
	}

	for range ticker.C {
		statusMutex.Lock()
		for i, svc := range serviceStatus {
			url := services[svc.Name]
			status := checkHealth(url)
			serviceStatus[i].Status = status
			serviceStatus[i].LastCheck = time.Now()
		}
		statusMutex.Unlock()

		broadcastServiceStatus()
	}
}

func checkHealth(url string) string {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return "down"
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		return "healthy"
	}
	return "unhealthy"
}

func broadcastServiceStatus() {
	statusMutex.RLock()
	data, _ := json.Marshal(map[string]interface{}{
		"type":    "service_status",
		"payload": serviceStatus,
	})
	statusMutex.RUnlock()

	broadcastToClients(data)
}

func broadcastToClients(message []byte) {
	clientsMutex.RLock()
	defer clientsMutex.RUnlock()

	for client := range clients {
		err := client.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			client.Close()
			delete(clients, client)
		}
	}
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	clientsMutex.Lock()
	clients[conn] = true
	clientsMutex.Unlock()

	// Send initial data
	logsMutex.RLock()
	initialLogs, _ := json.Marshal(map[string]interface{}{
		"type":    "initial_logs",
		"payload": trafficLogs,
	})
	logsMutex.RUnlock()
	conn.WriteMessage(websocket.TextMessage, initialLogs)

	statusMutex.RLock()
	initialStatus, _ := json.Marshal(map[string]interface{}{
		"type":    "service_status",
		"payload": serviceStatus,
	})
	statusMutex.RUnlock()
	conn.WriteMessage(websocket.TextMessage, initialStatus)

	// Keep connection alive
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			clientsMutex.Lock()
			delete(clients, conn)
			clientsMutex.Unlock()
			conn.Close()
			break
		}
	}
}

func trafficHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method == "POST" {
		var log TrafficLog
		if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		logsMutex.Lock()
		trafficLogs = append(trafficLogs, log)
		// Keep only last 1000 logs
		if len(trafficLogs) > 1000 {
			trafficLogs = trafficLogs[1:]
		}
		logsMutex.Unlock()

		// Broadcast to all connected clients
		data, _ := json.Marshal(map[string]interface{}{
			"type":    "new_log",
			"payload": log,
		})
		broadcastToClients(data)

		w.WriteHeader(http.StatusCreated)
		return
	}

	// GET request
	logsMutex.RLock()
	defer logsMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trafficLogs)
}

func getLogsHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	logsMutex.RLock()
	defer logsMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trafficLogs)
}

func getAnomaliesHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	logsMutex.RLock()
	defer logsMutex.RUnlock()

	anomalies := []TrafficLog{}
	for _, log := range trafficLogs {
		if log.Anomaly {
			anomalies = append(anomalies, log)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(anomalies)
}

func getStatusHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	statusMutex.RLock()
	defer statusMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(serviceStatus)
}

func getStatsHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	logsMutex.RLock()
	defer logsMutex.RUnlock()

	totalRequests := len(trafficLogs)
	authorizedRequests := 0
	anomalyCount := 0

	for _, log := range trafficLogs {
		if log.Authorized {
			authorizedRequests++
		}
		if log.Anomaly {
			anomalyCount++
		}
	}

	stats := map[string]interface{}{
		"total_requests":      totalRequests,
		"authorized_requests": authorizedRequests,
		"unauthorized_requests": totalRequests - authorizedRequests,
		"anomaly_count":       anomalyCount,
		"anomaly_rate":        float64(anomalyCount) / float64(totalRequests) * 100,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/ws", wsHandler)
	http.HandleFunc("/api/traffic", trafficHandler)
	http.HandleFunc("/api/logs", getLogsHandler)
	http.HandleFunc("/api/anomalies", getAnomaliesHandler)
	http.HandleFunc("/api/status", getStatusHandler)
	http.HandleFunc("/api/stats", getStatsHandler)
	http.HandleFunc("/health", healthHandler)

	fmt.Printf("Admin Backend starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
