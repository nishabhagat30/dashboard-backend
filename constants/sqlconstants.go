package constants

var DATABASE_URL string = GetEnv("DATABASE_URL", "postgresql://postgres:postgres@localhost:5432/event_db")
var DB_USERNAME string = GetEnv("DB_USERNAME", "postgres")
var DB_PASSWORD string = GetEnv("DB_PASSWORD", "postgres")
var MAX_DB_CONNECTIONS int = GetEnvInt("MAX_DB_CONNECTIONS", 20)
var DEFAULT_DB_SCHEMA = GetEnv("DEFAULT_SCHEMA", "public")
