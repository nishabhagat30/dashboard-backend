package storage

// SupabaseStorage is a boilerplate client for Supabase Storage.
// Replace the HTTP calls below with the official Supabase Go SDK
// once it stabilises, or keep using the REST API directly.
//
// Supabase Storage REST API reference:
//   https://supabase.com/docs/guides/storage/uploads/standard-uploads
//
// Required env vars:
//   SUPABASE_URL           e.g. https://your-project.supabase.co
//   SUPABASE_SERVICE_KEY   service-role JWT (keep secret — server side only)
//   SUPABASE_STORAGE_BUCKET  e.g. event-files

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/youorg/event-backend/constants"
	l "github.com/youorg/event-backend/logger"
)

type FileType string

const (
	FileTypeVoiceNote    FileType = "voice_notes"
	FileTypeVisitingCard FileType = "visiting_cards"
	FileTypeQRImage      FileType = "qr_images"
	FileTypeBanner       FileType = "banners"
)

type UploadResult struct {
	PublicURL string
	StorePath string
}

// UploadFile uploads a file to Supabase Storage and returns the public URL.
// objectPath format: {fileType}/{companyID}/{eventID}/{uuid}{ext}
func UploadFile(ctx context.Context, fileData []byte, fileName string, fileType FileType, companyID, eventID string) (*UploadResult, error) {
	if constants.SUPABASE_URL == "" || constants.SUPABASE_SERVICE_KEY == "" {
		return nil, fmt.Errorf("supabase configuration missing: set SUPABASE_URL and SUPABASE_SERVICE_KEY")
	}

	ext := filepath.Ext(fileName)
	objectName := fmt.Sprintf("%s/%s/%s/%s%s", fileType, companyID, eventID, uuid.NewString(), ext)
	bucket := constants.SUPABASE_STORAGE_BUCKET

	uploadURL := fmt.Sprintf("%s/storage/v1/object/%s/%s", constants.SUPABASE_URL, bucket, objectName)

	// Build multipart body
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, fmt.Errorf("create form file: %w", err)
	}
	if _, err = io.Copy(part, bytes.NewReader(fileData)); err != nil {
		return nil, fmt.Errorf("copy file data: %w", err)
	}
	writer.Close()

	// HTTP request to Supabase
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, &buf)
	if err != nil {
		return nil, fmt.Errorf("build upload request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+constants.SUPABASE_SERVICE_KEY)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("x-upsert", "false")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		l.SLogger.Errorf("Supabase upload error: %v", err)
		return nil, fmt.Errorf("supabase upload: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("supabase returned %d: %s", resp.StatusCode, string(body))
	}

	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s",
		constants.SUPABASE_URL, bucket, objectName)

	return &UploadResult{
		PublicURL: publicURL,
		StorePath: objectName,
	}, nil
}

// DeleteFile removes a file from Supabase Storage.
func DeleteFile(ctx context.Context, objectPath string) error {
	if constants.SUPABASE_URL == "" || constants.SUPABASE_SERVICE_KEY == "" {
		return fmt.Errorf("supabase configuration missing")
	}

	bucket := constants.SUPABASE_STORAGE_BUCKET
	deleteURL := fmt.Sprintf("%s/storage/v1/object/%s/%s", constants.SUPABASE_URL, bucket, objectPath)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, deleteURL, nil)
	if err != nil {
		return fmt.Errorf("build delete request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+constants.SUPABASE_SERVICE_KEY)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("supabase delete: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("supabase delete returned %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

// GetSignedURL returns a time-limited signed URL for a private file.
func GetSignedURL(ctx context.Context, objectPath string, expiresInSeconds int) (string, error) {
	if constants.SUPABASE_URL == "" || constants.SUPABASE_SERVICE_KEY == "" {
		return "", fmt.Errorf("supabase configuration missing")
	}

	bucket := constants.SUPABASE_STORAGE_BUCKET
	signURL := fmt.Sprintf("%s/storage/v1/object/sign/%s/%s?expiresIn=%d",
		constants.SUPABASE_URL, bucket, objectPath, expiresInSeconds)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, signURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+constants.SUPABASE_SERVICE_KEY)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("sign URL failed %d: %s", resp.StatusCode, string(body))
	}
	// NOTE: parse JSON response for signedURL key when integrating fully
	return string(body), nil
}
