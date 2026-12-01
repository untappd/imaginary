package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
)

const formFieldName = "file"
const maxMemory int64 = 1024 * 1024 * 64

const ImageSourceTypeBody ImageSourceType = "payload"

type BodyImageSource struct {
	Config *SourceConfig
}

func NewBodyImageSource(config *SourceConfig) ImageSource {
	return &BodyImageSource{config}
}

func (s *BodyImageSource) Matches(r *http.Request) bool {
	return r.Method == http.MethodPost || r.Method == http.MethodPut
}

func (s *BodyImageSource) GetImage(r *http.Request) ([]byte, error) {
	limit := s.Config.maxImageSize()
	if r.ContentLength > limit {
		return nil, ErrEntityTooLarge
	}
	r.Body = http.MaxBytesReader(nil, r.Body, limit)

	if isFormBody(r) {
		return readFormBody(r, limit)
	}
	return readRawBody(r)
}

func isFormBody(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/")
}

func readFormBody(r *http.Request, limit int64) ([]byte, error) {
	memory := maxMemory
	if limit < memory {
		memory = limit
	}
	err := r.ParseMultipartForm(memory)
	if err != nil {
		if isMaxBytesError(err) {
			return nil, ErrEntityTooLarge
		}
		return nil, err
	}

	file, _, err := r.FormFile(formFieldName)
	if err != nil {
		if isMaxBytesError(err) {
			return nil, ErrEntityTooLarge
		}
		return nil, err
	}
	defer file.Close()

	buf, err := io.ReadAll(file)
	if isMaxBytesError(err) {
		return nil, ErrEntityTooLarge
	}
	if len(buf) == 0 {
		err = ErrEmptyBody
	}

	return buf, err
}

func readRawBody(r *http.Request) ([]byte, error) {
	buf, err := io.ReadAll(r.Body)
	if isMaxBytesError(err) {
		return nil, ErrEntityTooLarge
	}
	return buf, err
}

func isMaxBytesError(err error) bool {
	var maxBytesError *http.MaxBytesError
	return errors.As(err, &maxBytesError)
}

func init() {
	RegisterSource(ImageSourceTypeBody, NewBodyImageSource)
}
