package utils

import (
	"errors"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func StringArrayContains(str string, array []string) bool {
	for _, a := range array {
		if a == str {
			return true
		}
	}
	return false
}

func ParseSQLString(urlStr string) (string, string, string, string, string, string, *url.URL, error) {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", "", "", "", "", "", nil, err
	}

	username := parsedURL.User.Username()
	password, _ := parsedURL.User.Password()
	hostname := parsedURL.Hostname()
	port := parsedURL.Port()
	dbname := strings.Trim(parsedURL.Path, "/")
	queryParms := parsedURL.RawQuery

	return username, password, hostname, port, dbname, queryParms, parsedURL, nil
}

func ConvertPgTypeUUIDToString(pgUUID pgtype.UUID) (string, error) {
	if !pgUUID.Valid {
		return "", errors.New("pgtype.UUID is not valid")
	}
	return uuid.UUID(pgUUID.Bytes).String(), nil
}
