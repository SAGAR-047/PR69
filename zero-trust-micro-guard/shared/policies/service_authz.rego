package service.authz

import future.keywords.if

# Default deny all
default allow = false

# Allow if service has valid identity and permissions
allow if {
    valid_identity
    has_permission
}

# Validate service identity
valid_identity if {
    input.service_id != ""
    startswith(input.service_id, "spiffe://zero-trust.local/")
}

# Check permissions based on service and action
has_permission if {
    input.service_id == "spiffe://zero-trust.local/admin-service"
    # Admin has all permissions
}

has_permission if {
    input.service_id == "spiffe://zero-trust.local/user-service"
    input.resource == "users"
    input.action in ["read", "create", "update"]
}

has_permission if {
    input.service_id == "spiffe://zero-trust.local/order-service"
    input.resource == "orders"
    input.action in ["read", "create", "update"]
}

has_permission if {
    input.service_id == "spiffe://zero-trust.local/order-service"
    input.resource == "users"
    input.action == "read"
}

# Deny attacker service
deny if {
    contains(input.service_id, "attacker")
}

deny if {
    input.service_id == ""
}

# Check for anomalies
anomaly if {
    # Unusual access patterns
    input.action == "delete"
    not contains(input.service_id, "admin")
}

anomaly if {
    # Access to sensitive resources
    input.resource == "admin"
    not contains(input.service_id, "admin")
}

# Rate limiting
rate_limit_exceeded if {
    input.request_count > 100
    input.time_window == "1m"
}
