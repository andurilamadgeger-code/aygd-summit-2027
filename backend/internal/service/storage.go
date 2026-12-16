package service

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/pp-kammi/aygd-summit-2027/backend/internal/model"
)

// Storage defines a modular persistence interface for registrations.
type Storage interface {
	SaveDelegate(d model.DelegateRegistration) error
	SavePartner(p model.PartnerRegistration) error
}

// CSVStorage persists registrations to a local CSV file and optionally forwards to a webhook.
type CSVStorage struct {
	mu         sync.Mutex
	filePath   string
	webhookURL string
	httpClient *http.Client
}

func NewCSVStorage(filePath, webhookURL string) (*CSVStorage, error) {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	return &CSVStorage{
		filePath:   filePath,
		webhookURL: webhookURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}, nil
}

func (s *CSVStorage) SaveDelegate(d model.DelegateRegistration) error {
	row := []string{
		"delegate", d.ID, d.CreatedAt.Format(time.RFC3339),
		d.FullName, d.Email, d.WhatsApp, d.Country,
		d.Institution, d.FundingTrack, d.Commission, d.DocumentURL,
	}
	if err := s.appendRow(row); err != nil {
		return err
	}
	s.forwardWebhook("delegate", d)
	return nil
}

func (s *CSVStorage) SavePartner(p model.PartnerRegistration) error {
	row := []string{
		"partner", p.ID, p.CreatedAt.Format(time.RFC3339),
		p.OrganizationName, p.Email, p.WhatsApp, p.ContactPerson,
		p.PartnershipTier, p.Notes, "", "",
	}
	if err := s.appendRow(row); err != nil {
		return err
	}
	s.forwardWebhook("partner", p)
	return nil
}

func (s *CSVStorage) appendRow(row []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.OpenFile(s.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if err := w.Write(row); err != nil {
		return err
	}
	w.Flush()
	return w.Error()
}

func (s *CSVStorage) forwardWebhook(kind string, payload any) {
	if s.webhookURL == "" {
		return
	}
	body, err := json.Marshal(map[string]any{
		"type": kind,
		"data": payload,
	})
	if err != nil {
		return
	}
	go func() {
		req, err := http.NewRequest(http.MethodPost, s.webhookURL, bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := s.httpClient.Do(req)
		if err == nil {
			resp.Body.Close()
		}
	}()
}
