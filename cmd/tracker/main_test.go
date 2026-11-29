package main

import (
	"net/http/httptest"
	"testing"
)

func TestLocalWriteRequiresSameOriginWhenOriginIsPresent(t *testing.T) {
	request := httptest.NewRequest("POST", "http://localhost:8080/actors", nil)
	request.RemoteAddr = "127.0.0.1:5000"
	if !authorizedWrite(request, "") {
		t.Fatal("expected loopback request without origin to be accepted")
	}
	request.Header.Set("Origin", "http://localhost:8080")
	if !authorizedWrite(request, "") {
		t.Fatal("expected same-origin loopback request to be accepted")
	}
	request.Header.Set("Origin", "https://evil.example")
	if authorizedWrite(request, "") {
		t.Fatal("expected cross-origin loopback request to be rejected")
	}
	request.Header.Del("Origin")
	request.Header.Set("Sec-Fetch-Site", "cross-site")
	if authorizedWrite(request, "") {
		t.Fatal("expected cross-site fetch metadata to be rejected")
	}
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	if !authorizedWrite(request, "") {
		t.Fatal("expected same-origin fetch metadata to be accepted")
	}
}

func TestBearerWriteAuthorization(t *testing.T) {
	request := httptest.NewRequest("POST", "http://localhost:8080/api/events", nil)
	request.Header.Set("Authorization", "Bearer secret")
	if !authorizedWrite(request, "secret") {
		t.Fatal("expected matching bearer token to be accepted")
	}
	if authorizedWrite(request, "other") {
		t.Fatal("expected mismatched bearer token to be rejected")
	}
}

func TestInvalidFormTimeIsRejected(t *testing.T) {
	if _, err := formTime("not-a-date"); err == nil {
		t.Fatal("expected malformed form time to be rejected")
	}
	if _, err := formTime("2026-01-01T10:30"); err != nil {
		t.Fatalf("expected valid form time, got %v", err)
	}
}

func TestStrictJSONRejectsUnknownFields(t *testing.T) {
	var event struct {
		ID string `json:"id"`
	}
	if err := decodeJSONStrict([]byte(`{"id":"evt","typo":true}`), &event); err == nil {
		t.Fatal("expected unknown JSON field to be rejected")
	}
	if err := decodeJSONStrict([]byte(`{"id":"evt"}`), &event); err != nil {
		t.Fatalf("expected known JSON field to decode, got %v", err)
	}
}
