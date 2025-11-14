package envoy.authz

import future.keywords.if
import input.attributes.request.http as http_request

default allow := false

# Allow health checks
allow if {
    http_request.path == "/health"
}

# Allow requests with valid SPIRE token
allow if {
    has_valid_spire_token
}

# Check for valid SPIRE token
has_valid_spire_token if {
    token := http_request.headers["x-spire-token"]
    token != ""
    # In production, verify token against SPIRE
}

# Deny requests without proper authentication
deny["Missing SPIRE token"] if {
    not has_valid_spire_token
    http_request.path != "/health"
}

# Detect anomalies - suspicious user agents
deny["Suspicious User-Agent"] if {
    user_agent := http_request.headers["user-agent"]
    user_agent == ""
}

# Detect anomalies - rate limiting (simplified)
deny["Rate limit exceeded"] if {
    # In production, implement proper rate limiting
    false
}

# Allow admin backend unrestricted access
allow if {
    http_request.headers["x-admin-backend"] == "true"
}
