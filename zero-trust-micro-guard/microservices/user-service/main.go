package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type User struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	Created  time.Time `json:"created"`
}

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

var (
	users      = make(map[string]User)
	usersMutex sync.RWMutex
	trafficLog []TrafficLog
	logMutex   sync.RWMutex
)

func init() {
	users["user1"] = User{ID: "user1", Name: "John Doe", Email: "john@example.com", Role: "customer", Created: time.Now()}
	users["user2"] = User{ID: "user2", Name: "Jane Smith", Email: "jane@example.com", Role: "admin", Created: time.Now()}
}

func logTraffic(service, method, path, sourceIP string, authorized, anomaly bool, description string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	entry := TrafficLog{
		Timestamp:   time.Now(),
		Service:     service,
		Method:      method,
		Path:        path,
		SourceIP:    sourceIP,
		Authorized:  authorized,
		Anomaly:     anomaly,
		Description: description,
	}

	trafficLog = append(trafficLog, entry)

	// Send to admin backend
	go sendToAdmin(entry)
}

func sendToAdmin(entry TrafficLog) {
	adminURL := os.Getenv("ADMIN_BACKEND_URL")
	if adminURL == "" {
		adminURL = "http://localhost:8080"
	}

	data, _ := json.Marshal(entry)
	req, _ := http.NewRequest("POST", adminURL+"/api/traffic", nil)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	client.Do(req)
}

func detectAnomaly(r *http.Request) (bool, string) {
	// Simple anomaly detection rules
	userAgent := r.Header.Get("User-Agent")

	// Check for suspicious patterns
	if userAgent == "" {
		return true, "Missing User-Agent header"
	}

	if len(r.Header.Get("X-Forwarded-For")) > 100 {
		return true, "Suspicious X-Forwarded-For header"
	}

	// Check for rapid requests (basic rate limiting)
	// In production, this would be more sophisticated

	return false, ""
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-SPIRE-Token")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy", "service": "user-service"})
}

func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	sourceIP := r.RemoteAddr
	anomaly, desc := detectAnomaly(r)

	// Check for SPIRE token (in production, verify it)
	spireToken := r.Header.Get("X-SPIRE-Token")
	authorized := spireToken != ""

	if !authorized {
		logTraffic("user-service", r.Method, r.URL.Path, sourceIP, false, true, "Missing SPIRE token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	logTraffic("user-service", r.Method, r.URL.Path, sourceIP, authorized, anomaly, desc)

	usersMutex.RLock()
	defer usersMutex.RUnlock()

	userList := make([]User, 0, len(users))
	for _, user := range users {
		userList = append(userList, user)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(userList)
}

func getUserHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	sourceIP := r.RemoteAddr
	anomaly, desc := detectAnomaly(r)

	spireToken := r.Header.Get("X-SPIRE-Token")
	authorized := spireToken != ""

	if !authorized {
		logTraffic("user-service", r.Method, r.URL.Path, sourceIP, false, true, "Missing SPIRE token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	logTraffic("user-service", r.Method, r.URL.Path, sourceIP, authorized, anomaly, desc)

	userID := r.URL.Query().Get("id")
	if userID == "" {
		http.Error(w, "User ID required", http.StatusBadRequest)
		return
	}

	usersMutex.RLock()
	user, exists := users[userID]
	usersMutex.RUnlock()

	if !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sourceIP := r.RemoteAddr
	anomaly, desc := detectAnomaly(r)

	spireToken := r.Header.Get("X-SPIRE-Token")
	authorized := spireToken != ""

	if !authorized {
		logTraffic("user-service", r.Method, r.URL.Path, sourceIP, false, true, "Missing SPIRE token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	logTraffic("user-service", r.Method, r.URL.Path, sourceIP, authorized, anomaly, desc)

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user.Created = time.Now()

	usersMutex.Lock()
	users[user.ID] = user
	usersMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/users", getUsersHandler)
	http.HandleFunc("/user", getUserHandler)
	http.HandleFunc("/user/create", createUserHandler)

	fmt.Printf("User Service starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
