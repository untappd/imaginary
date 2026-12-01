package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
)

const fixtureFile = "testdata/large.jpg"

func TestSourceBodyMatch(t *testing.T) {
	u, _ := url.Parse("http://foo")
	req := &http.Request{Method: http.MethodPost, URL: u}
	source := NewBodyImageSource(&SourceConfig{})

	if !source.Matches(req) {
		t.Error("Cannot match the request")
	}
}

func TestBodyImageSource(t *testing.T) {
	var body []byte
	var err error

	source := NewBodyImageSource(&SourceConfig{})
	fakeHandler := func(w http.ResponseWriter, r *http.Request) {
		if !source.Matches(r) {
			t.Fatal("Cannot match the request")
		}

		body, err = source.GetImage(r)
		if err != nil {
			t.Fatalf("Error while reading the body: %s", err)
		}
		_, _ = w.Write(body)
	}

	file, _ := os.Open(fixtureFile)
	r, _ := http.NewRequest(http.MethodPost, "http://foo/bar", file)
	w := httptest.NewRecorder()
	fakeHandler(w, r)

	buf, _ := os.ReadFile(fixtureFile)
	if len(body) != len(buf) {
		t.Error("Invalid response body")
	}
}

func TestBodyImageSourceRawBodyLimit(t *testing.T) {
	source := NewBodyImageSource(&SourceConfig{MaxAllowedSize: 10})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte("01234567890")))
	req.ContentLength = -1

	_, err := source.GetImage(req)
	sourceErr, ok := err.(Error)
	if !ok || sourceErr.HTTPCode() != http.StatusRequestEntityTooLarge {
		t.Fatalf("Expected HTTP 413, got %v", err)
	}
}

func TestBodyImageSourceMultipartBodyLimit(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile(formFieldName, "large.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("01234567890")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	source := NewBodyImageSource(&SourceConfig{MaxAllowedSize: 10})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body.Bytes()))
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.ContentLength = -1

	_, err = source.GetImage(req)
	sourceErr, ok := err.(Error)
	if !ok || sourceErr.HTTPCode() != http.StatusRequestEntityTooLarge {
		t.Fatalf("Expected HTTP 413, got %v", err)
	}
}

func testReadBody(t *testing.T) {
	var body []byte
	var err error

	source := NewBodyImageSource(&SourceConfig{})
	fakeHandler := func(w http.ResponseWriter, r *http.Request) {
		if !source.Matches(r) {
			t.Fatal("Cannot match the request")
		}

		body, err = source.GetImage(r)
		if err != nil {
			t.Fatalf("Error while reading the body: %s", err)
		}
		_, _ = w.Write(body)
	}

	file, _ := os.Open(fixtureFile)
	r, _ := http.NewRequest(http.MethodPost, "http://foo/bar", file)
	w := httptest.NewRecorder()
	fakeHandler(w, r)

	buf, _ := os.ReadFile(fixtureFile)
	if len(body) != len(buf) {
		t.Error("Invalid response body")
	}
}
