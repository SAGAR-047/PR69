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

type Order struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	ProductName string    `json:"product_name"`
	Amount      float64   `json:"amount"`
	Status      string    `json:"status"`
	Created     time.Time `json:"created"`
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
	orders      = make(map[string]Order)
	ordersMutex sync.RWMutex
	trafficLog  []TrafficLog
	logMutex    sync.RWMutex
)

func init() {
	orders["order1"] = Order{
		ID:          "order1",
		UserID:      "user1",
		ProductName: "Laptop",
		Amount:      999.99,
		Status:      "completed",
		Created:     time.Now().Add(-24 * time.Hour),
	}
	orders["order2"] = Order{
		ID:          "order2",
		UserID:      "user1",
		ProductName: "Mouse",
		Amount:      29.99,
		Status:      "pending",
		Created:     time.Now(),
	}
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
	userAgent := r.Header.Get("User-Agent")

	if userAgent == "" {
		return true, "Missing User-Agent header"
	}

	if len(r.Header.Get("X-Forwarded-For")) > 100 {
		return true, "Suspicious X-Forwarded-For header"
	}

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
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy", "service": "order-service"})
}

func getOrdersHandler(w http.ResponseWriter, r *http.Request) {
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
		logTraffic("order-service", r.Method, r.URL.Path, sourceIP, false, true, "Missing SPIRE token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	logTraffic("order-service", r.Method, r.URL.Path, sourceIP, authorized, anomaly, desc)

	ordersMutex.RLock()
	defer ordersMutex.RUnlock()

	orderList := make([]Order, 0, len(orders))
	for _, order := range orders {
		orderList = append(orderList, order)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orderList)
}

func getOrderHandler(w http.ResponseWriter, r *http.Request) {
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
		logTraffic("order-service", r.Method, r.URL.Path, sourceIP, false, true, "Missing SPIRE token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	logTraffic("order-service", r.Method, r.URL.Path, sourceIP, authorized, anomaly, desc)

	orderID := r.URL.Query().Get("id")
	if orderID == "" {
		http.Error(w, "Order ID required", http.StatusBadRequest)
		return
	}

	ordersMutex.RLock()
	order, exists := orders[orderID]
	ordersMutex.RUnlock()

	if !exists {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func createOrderHandler(w http.ResponseWriter, r *http.Request) {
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
		logTraffic("order-service", r.Method, r.URL.Path, sourceIP, false, true, "Missing SPIRE token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	logTraffic("order-service", r.Method, r.URL.Path, sourceIP, authorized, anomaly, desc)

	var order Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	order.Created = time.Now()
	order.Status = "pending"

	ordersMutex.Lock()
	orders[order.ID] = order
	ordersMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/orders", getOrdersHandler)
	http.HandleFunc("/order", getOrderHandler)
	http.HandleFunc("/order/create", createOrderHandler)

	fmt.Printf("Order Service starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
