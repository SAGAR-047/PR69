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

type Payment struct {
	ID          string    `json:"id"`
	OrderID     string    `json:"order_id"`
	Amount      float64   `json:"amount"`
	Method      string    `json:"method"`
	Status      string    `json:"status"`
	ProcessedAt time.Time `json:"processed_at"`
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
	payments      = make(map[string]Payment)
	paymentsMutex sync.RWMutex
	trafficLog    []TrafficLog
	logMutex      sync.RWMutex
)

func init() {
	payments["payment1"] = Payment{
		ID:          "payment1",
		OrderID:     "order1",
		Amount:      999.99,
		Method:      "credit_card",
		Status:      "completed",
		ProcessedAt: time.Now().Add(-24 * time.Hour),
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

	// Check for suspicious payment amounts
	if r.Method == "POST" {
		var payment Payment
		// This is simplified; in production decode properly
		if payment.Amount > 10000 {
			return true, "Unusually high payment amount"
		}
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
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy", "service": "payment-service"})
}

func getPaymentsHandler(w http.ResponseWriter, r *http.Request) {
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
		logTraffic("payment-service", r.Method, r.URL.Path, sourceIP, false, true, "Missing SPIRE token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	logTraffic("payment-service", r.Method, r.URL.Path, sourceIP, authorized, anomaly, desc)

	paymentsMutex.RLock()
	defer paymentsMutex.RUnlock()

	paymentList := make([]Payment, 0, len(payments))
	for _, payment := range payments {
		paymentList = append(paymentList, payment)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(paymentList)
}

func getPaymentHandler(w http.ResponseWriter, r *http.Request) {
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
		logTraffic("payment-service", r.Method, r.URL.Path, sourceIP, false, true, "Missing SPIRE token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	logTraffic("payment-service", r.Method, r.URL.Path, sourceIP, authorized, anomaly, desc)

	paymentID := r.URL.Query().Get("id")
	if paymentID == "" {
		http.Error(w, "Payment ID required", http.StatusBadRequest)
		return
	}

	paymentsMutex.RLock()
	payment, exists := payments[paymentID]
	paymentsMutex.RUnlock()

	if !exists {
		http.Error(w, "Payment not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payment)
}

func processPaymentHandler(w http.ResponseWriter, r *http.Request) {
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
		logTraffic("payment-service", r.Method, r.URL.Path, sourceIP, false, true, "Missing SPIRE token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	logTraffic("payment-service", r.Method, r.URL.Path, sourceIP, authorized, anomaly, desc)

	var payment Payment
	if err := json.NewDecoder(r.Body).Decode(&payment); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	payment.ProcessedAt = time.Now()
	payment.Status = "completed"

	paymentsMutex.Lock()
	payments[payment.ID] = payment
	paymentsMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(payment)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/payments", getPaymentsHandler)
	http.HandleFunc("/payment", getPaymentHandler)
	http.HandleFunc("/payment/process", processPaymentHandler)

	fmt.Printf("Payment Service starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
