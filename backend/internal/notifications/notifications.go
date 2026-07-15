package notifications

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// NotificationProvider defines the contract for sending notifications (SMS, WhatsApp, etc.)
type NotificationProvider interface {
	SendOTP(phoneNumber string, otp string) error
}

type mockNotificationProvider struct{}

// NewMockNotificationProvider creates a console-based notification sender
func NewMockNotificationProvider() NotificationProvider {
	return &mockNotificationProvider{}
}

func (p *mockNotificationProvider) SendOTP(phoneNumber string, otp string) error {
	log.Printf("\n[NOTIFICATION SENT]\nTarget Mobile: %s\nOTP Code: %s\nMessage: Your OTP for forgot password is %s. It is valid for 5 minutes. Do not share it.\n", phoneNumber, otp, otp)
	return nil
}

type twilioNotificationProvider struct {
	accountSid string
	authToken  string
	fromNumber string
}

// NewTwilioNotificationProvider creates an SMS sender using Twilio's HTTP API
func NewTwilioNotificationProvider(accountSid, authToken, fromNumber string) NotificationProvider {
	return &twilioNotificationProvider{
		accountSid: accountSid,
		authToken:  authToken,
		fromNumber: fromNumber,
	}
}

func (p *twilioNotificationProvider) SendOTP(phoneNumber string, otp string) error {
	// Standardize phone number with +91 country prefix
	if !strings.HasPrefix(phoneNumber, "+") {
		if strings.HasPrefix(phoneNumber, "91") && len(phoneNumber) == 12 {
			phoneNumber = "+" + phoneNumber
		} else {
			phoneNumber = "+91" + phoneNumber
		}
	}

	apiURL := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", p.accountSid)
	
	v := url.Values{}
	v.Set("To", phoneNumber)
	v.Set("From", p.fromNumber)
	v.Set("Body", fmt.Sprintf("Your OTP for forgot password is %s. Valid for 5 minutes.", otp))

	req, err := http.NewRequest("POST", apiURL, strings.NewReader(v.Encode()))
	if err != nil {
		return err
	}

	req.SetBasicAuth(p.accountSid, p.authToken)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("twilio API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	log.Printf("[SMS SENT - TWILIO] OTP sent successfully to %s", phoneNumber)
	return nil
}

type fast2SMSNotificationProvider struct {
	apiKey string
}

// NewFast2SMSNotificationProvider creates an SMS sender using Fast2SMS Gateway (popular in India)
func NewFast2SMSNotificationProvider(apiKey string) NotificationProvider {
	return &fast2SMSNotificationProvider{
		apiKey: apiKey,
	}
}

func (p *fast2SMSNotificationProvider) SendOTP(phoneNumber string, otp string) error {
	// Fast2SMS requires 10-digit number
	phoneNumber = strings.TrimPrefix(phoneNumber, "+91")
	phoneNumber = strings.TrimPrefix(phoneNumber, "91")

	apiURL := "https://www.fast2sms.com/dev/bulkV2"
	
	payload := map[string]interface{}{
		"variables_values": otp,
		"route":            "otp",
		"numbers":          phoneNumber,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}

	req.Header.Set("authorization", p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Fast2SMS API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	log.Printf("[SMS SENT - FAST2SMS] OTP sent successfully to %s", phoneNumber)
	return nil
}
