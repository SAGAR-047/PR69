package envoy.authz

import input.attributes.request.http as http_request

# Default deny
default allow = false

# Allow health checks
allow {
    http_request.path == "/health"
}

# Allow authenticated requests with valid SPIFFE ID
allow {
    valid_spiffe_id
    valid_method
    valid_path
}

# Validate SPIFFE ID from mTLS certificate
valid_spiffe_id {
    # Check if the request has a valid SPIFFE ID in the certificate
    input.attributes.source.principal != ""
    startswith(input.attributes.source.principal, "spiffe://zero-trust.local/")
}

# Validate HTTP method
valid_method {
    http_request.method == "GET"
}

valid_method {
    http_request.method == "POST"
    authorized_for_write
}

valid_method {
    http_request.method == "PUT"
    authorized_for_write
}

valid_method {
    http_request.method == "DELETE"
    authorized_for_write
}

# Check write authorization
authorized_for_write {
    # Admin service can write
    contains(input.attributes.source.principal, "admin-service")
}

authorized_for_write {
    # User service can write to user endpoints
    contains(input.attributes.source.principal, "user-service")
    startswith(http_request.path, "/users")
}

authorized_for_write {
    # Order service can write to order endpoints
    contains(input.attributes.source.principal, "order-service")
    startswith(http_request.path, "/orders")
}

# Validate request path
valid_path {
    # User service paths
    startswith(http_request.path, "/users")
}

valid_path {
    # Order service paths
    startswith(http_request.path, "/orders")
}

valid_path {
    # Admin paths
    startswith(http_request.path, "/admin")
    contains(input.attributes.source.principal, "admin-service")
}

valid_path {
    # Monitoring paths
    startswith(http_request.path, "/metrics")
}

valid_path {
    # WebSocket paths
    startswith(http_request.path, "/ws")
}

# Rate limiting check
rate_limit_ok {
    # Simple rate limit: allow if not too many requests
    # In production, this would check against a rate limit store
    true
}

# Anomaly detection
anomaly_detected {
    # Detect suspicious patterns
    suspicious_user_agent
}

anomaly_detected {
    # Detect unusual request patterns
    unusual_request_pattern
}

suspicious_user_agent {
    contains(lower(http_request.headers["user-agent"]), "attack")
}

suspicious_user_agent {
    contains(lower(http_request.headers["user-agent"]), "malicious")
}

unusual_request_pattern {
    # Detect SQL injection attempts
    contains(lower(http_request.path), "union select")
}

unusual_request_pattern {
    # Detect XSS attempts
    contains(lower(http_request.path), "<script>")
}

# Response decision
decision = {
    "allowed": allow,
    "headers": headers,
    "body": body,
    "http_status": status_code
}

headers = {"x-policy-result": result_message}

result_message = "allowed" {
    allow
}

result_message = "denied" {
    not allow
}

body = "Access denied by policy" {
    not allow
}

body = "" {
    allow
}

status_code = 200 {
    allow
}

status_code = 403 {
    not allow
}
