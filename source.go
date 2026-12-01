package main

import (
	"net/http"
	"net/url"
)

const defaultMaxImageSize int64 = 64 << 20

type ImageSourceType string
type ImageSourceFactoryFunction func(*SourceConfig) ImageSource

type SourceConfig struct {
	AuthForwarding bool
	Authorization  string
	MountPath      string
	Type           ImageSourceType
	ForwardHeaders []string
	AllowedOrigins []*url.URL
	MaxAllowedSize int
}

func (c *SourceConfig) maxImageSize() int64 {
	if c.MaxAllowedSize > 0 {
		return int64(c.MaxAllowedSize)
	}
	return defaultMaxImageSize
}

var imageSourceMap = make(map[ImageSourceType]ImageSource)
var imageSourceFactoryMap = make(map[ImageSourceType]ImageSourceFactoryFunction)

type ImageSource interface {
	Matches(*http.Request) bool
	GetImage(*http.Request) ([]byte, error)
}

func RegisterSource(sourceType ImageSourceType, factory ImageSourceFactoryFunction) {
	imageSourceFactoryMap[sourceType] = factory
}

func LoadSources(o ServerOptions) {
	for name, factory := range imageSourceFactoryMap {
		imageSourceMap[name] = factory(&SourceConfig{
			Type:           name,
			MountPath:      o.Mount,
			AuthForwarding: o.AuthForwarding,
			Authorization:  o.Authorization,
			AllowedOrigins: o.AllowedOrigins,
			MaxAllowedSize: o.MaxAllowedSize,
			ForwardHeaders: o.ForwardHeaders,
		})
	}
}

func MatchSource(req *http.Request) ImageSource {
	for _, source := range imageSourceMap {
		if source.Matches(req) {
			return source
		}
	}
	return nil
}
