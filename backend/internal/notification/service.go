package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/smtp"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type Config struct {
	SMSProvider       string
	TwilioAccountSID  string
	TwilioAuthToken   string
	TwilioPhoneNumber string
	EmailProvider     string
	SMTPHost          string
	SMTPPort          string
	SMTPUser          string
	SMTPPassword      string
	SMTPFrom          string
	SendGridAPIKey    string
}

type Service struct {
	db  *sqlx.DB
	cfg Config
}

func NewService(db *sqlx.DB, cfg Config) *Service {
	return &Service{
		db:  db,
		cfg: cfg,
	}
}

// SendNotification creates and registers a notification, then dispatches it asynchronously
func (s *Service) SendNotification(ctx context.Context, userID uuid.UUID, title, message, channel string) (*Notification, error) {
	n := &Notification{
		ID:        uuid.New(),
		UserID:    userID,
		Title:     title,
		Message:   message,
		Channel:   channel,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	query := `INSERT INTO notifications (id, user_id, title, message, channel, status, created_at)
              VALUES (:id, :user_id, :title, :message, :channel, :status, :created_at)`

	_, err := s.db.NamedExecContext(ctx, query, n)
	if err != nil {
		return nil, fmt.Errorf("failed to save notification: %w", err)
	}

	// Dispatch notification asynchronously to keep API endpoints lightning fast!
	go s.dispatchNotification(n)

	return n, nil
}

// GetInAppNotifications retrieves all in-app notifications for a user
func (s *Service) GetInAppNotifications(ctx context.Context, userID uuid.UUID) ([]Notification, error) {
	var list []Notification
	query := `SELECT id, user_id, title, message, channel, status, created_at 
              FROM notifications 
              WHERE user_id = $1 AND channel = 'in-app' 
              ORDER BY created_at DESC`
	
	err := s.db.SelectContext(ctx, &list, query, userID)
	if err != nil {
		return nil, err
	}
	return list, nil
}

// MarkAsRead marks a specific or all in-app notifications as read
func (s *Service) MarkAsRead(ctx context.Context, userID uuid.UUID, notificationID *uuid.UUID) error {
	if notificationID != nil {
		query := `UPDATE notifications SET status = 'read' WHERE id = $1 AND user_id = $2 AND channel = 'in-app'`
		_, err := s.db.ExecContext(ctx, query, *notificationID, userID)
		return err
	}

	query := `UPDATE notifications SET status = 'read' WHERE user_id = $1 AND channel = 'in-app' AND status != 'read'`
	_, err := s.db.ExecContext(ctx, query, userID)
	return err
}

func (s *Service) dispatchNotification(n *Notification) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Get recipient details (email and phone number)
	var recipient struct {
		Email string `db:"email"`
		Phone string `db:"phone"`
	}

	err := s.db.GetContext(ctx, &recipient, "SELECT email, COALESCE(phone, '') as phone FROM users WHERE id = $1", n.UserID)
	if err != nil {
		slog.Error("Failed to fetch notification recipient details", "user_id", n.UserID, "error", err)
		s.updateStatus(ctx, n.ID, "failed", fmt.Sprintf("failed to fetch user details: %v", err))
		return
	}

	var payload string
	var dispatchErr error

	switch n.Channel {
	case "email":
		payload, dispatchErr = s.sendEmail(recipient.Email, n.Title, n.Message)
	case "sms":
		if recipient.Phone == "" {
			dispatchErr = fmt.Errorf("user phone number is missing")
		} else {
			payload, dispatchErr = s.sendSMS(recipient.Phone, n.Message)
		}
	case "in-app":
		// In-app notifications are delivered natively via DB query, no external service dispatch needed!
		s.updateStatus(ctx, n.ID, "unread", "Delivered to local inbox")
		return
	default:
		dispatchErr = fmt.Errorf("unsupported notification channel: %s", n.Channel)
	}

	if dispatchErr != nil {
		slog.Error("Notification dispatch failed", "notification_id", n.ID, "channel", n.Channel, "error", dispatchErr)
		s.updateStatus(ctx, n.ID, "failed", dispatchErr.Error())
	} else {
		slog.Info("Notification dispatched successfully", "notification_id", n.ID, "channel", n.Channel)
		s.updateStatus(ctx, n.ID, "sent", payload)
	}
}

func (s *Service) sendEmail(toEmail, subject, body string) (string, error) {
	if s.cfg.EmailProvider == "mock" || s.cfg.EmailProvider == "" {
		slog.Info("MOCK EMAIL: Dispatched successfully", "to", toEmail, "subject", subject, "body", body)
		return "Mock dispatch successful", nil
	}

	if s.cfg.EmailProvider == "smtp" {
		msg := fmt.Sprintf("From: %s\nTo: %s\nSubject: %s\n\n%s", s.cfg.SMTPFrom, toEmail, subject, body)
		auth := smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPassword, s.cfg.SMTPHost)
		addr := fmt.Sprintf("%s:%s", s.cfg.SMTPHost, s.cfg.SMTPPort)

		err := smtp.SendMail(addr, auth, s.cfg.SMTPFrom, []string{toEmail}, []byte(msg))
		if err != nil {
			return "", err
		}
		return "SMTP transmission succeeded", nil
	}

	if s.cfg.EmailProvider == "sendgrid" {
		url := "https://api.sendgrid.com/v3/mail/send"
		bodyMap := map[string]interface{}{
			"personalizations": []map[string]interface{}{
				{
					"to": []map[string]string{
						{"email": toEmail},
					},
				},
			},
			"from": map[string]string{
				"email": s.cfg.SMTPFrom,
			},
			"subject": subject,
			"content": []map[string]string{
				{
					"type":  "text/plain",
					"value": body,
				},
			},
		}

		bodyBytes, _ := json.Marshal(bodyMap)
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyBytes))
		if err != nil {
			return "", err
		}

		req.Header.Set("Authorization", "Bearer "+s.cfg.SendGridAPIKey)
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
			return "", fmt.Errorf("sendgrid returned status %s", resp.Status)
		}

		return "SendGrid transmission accepted", nil
	}

	return "", fmt.Errorf("unconfigured email provider: %s", s.cfg.EmailProvider)
}

func (s *Service) sendSMS(toPhone, message string) (string, error) {
	if s.cfg.SMSProvider == "mock" || s.cfg.SMSProvider == "" {
		slog.Info("MOCK SMS: Dispatched successfully", "to", toPhone, "message", message)
		return "Mock dispatch successful", nil
	}

	if s.cfg.SMSProvider == "twilio" {
		endpoint := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", s.cfg.TwilioAccountSID)

		data := url.Values{}
		data.Set("To", toPhone)
		data.Set("From", s.cfg.TwilioPhoneNumber)
		data.Set("Body", message)

		req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
		if err != nil {
			return "", err
		}

		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.SetBasicAuth(s.cfg.TwilioAccountSID, s.cfg.TwilioAuthToken)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
			return "", fmt.Errorf("twilio returned status %s", resp.Status)
		}

		var result map[string]interface{}
		_ = json.NewDecoder(resp.Body).Decode(&result)
		sid, _ := result["sid"].(string)

		return fmt.Sprintf("Twilio Message SID: %s", sid), nil
	}

	return "", fmt.Errorf("unconfigured SMS provider: %s", s.cfg.SMSProvider)
}

func (s *Service) updateStatus(ctx context.Context, notificationID uuid.UUID, status, payload string) {
	// 1. Update main notification status
	_, err := s.db.ExecContext(ctx, "UPDATE notifications SET status = $1 WHERE id = $2", status, notificationID)
	if err != nil {
		slog.Error("Failed to update notification status", "notification_id", notificationID, "error", err)
	}

	// 2. Log transmission trace details
	logID := uuid.New()
	_, err = s.db.ExecContext(ctx, "INSERT INTO notification_logs (id, notification_id, sent_at, response_payload) VALUES ($1, $2, $3, $4)",
		logID, notificationID, time.Now(), payload)
	if err != nil {
		slog.Error("Failed to log notification transmission trace", "notification_id", notificationID, "error", err)
	}
}
