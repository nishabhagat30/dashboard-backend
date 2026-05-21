package constants

import (
	"go.uber.org/zap/zapcore"
)

const PRODUCTION_ENV string = "prod"

var PORT int = GetEnvInt("PORT", 8080)
var DEPLOYMENT_ENV string = GetEnv("DEPLOYMENT_ENV", "dev")
var VERSION string = GetEnv("VERSION", "1.0.0")
var LOG_FORMAT string = GetEnv("LOG_FORMAT", "console")

var JWT_SECRET_KEY string = GetEnv("JWT_SECRET_KEY", "")
var REFRESH_TOKEN_SECRET string = GetEnv("REFRESH_TOKEN_SECRET", "")
var DECRYPTION_SECRET_KEY = GetEnv("DECRYPTION_SECRET_KEY", "")

// Supabase Storage
var SUPABASE_URL string = GetEnv("SUPABASE_URL", "")
var SUPABASE_SERVICE_KEY string = GetEnv("SUPABASE_SERVICE_KEY", "")
var SUPABASE_STORAGE_BUCKET string = GetEnv("SUPABASE_STORAGE_BUCKET", "event-files")

// Zap Logger Configurations
var TIME_ENCODING_FORMAT = zapcore.RFC3339TimeEncoder

const TIMESTAMP_KEY = "timestamp"
const LOGGING_LEVEL_KEY = "severity"
const MESSAGE_KEY = "message"
const TRACE_KEY = "traceback"

// Public paths (no auth required)
const HEALTHCHECK_PATH string = "/api/healthz"
const LOGIN_PATH string = "/api/v1/auth/login"
const REFRESH_TOKEN_PATH string = "/api/v1/auth/refresh_token"
const ADMIN_REGISTER_PATH string = "/api/v1/auth/admin/register"

// Roles
const ROLE_SUPER_ADMIN = "super.admin"
const ROLE_EVENT_ADMIN = "event.admin"
const ROLE_EVENT_USER = "event.user"
