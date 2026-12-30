package handler

import (
	"bytes"
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"slices"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	_ "golang.org/x/image/webp"
)

type studioRequest struct {
	Model   string `json:"model"`
	Size    string `json:"size"`
	Quality string `json:"quality"`
	Prompt  string `json:"prompt"`
}

func (req studioRequest) valid() bool {
	sizes := []string{"1024x1024", "1536x1024", "1024x1536", "2048x2048", "2048x1152", "1152x2048", "3840x2160", "2160x3840"}
	switch req.Model {
	case "gpt-image-2", "gpt-image-2.5-flare", "gpt-image-2.5-sunburst", "gpt-image-2.6-flare", "gpt-image-2.6-sunburst":
	default:
		return false
	}
	return strings.TrimSpace(req.Prompt) != "" && slices.Contains(sizes, req.Size) && slices.Contains([]string{"low", "medium", "high"}, req.Quality)
}

const studioImageLimit = 20 << 20

func validStudioEdit(raw []byte, contentType string) bool {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
		return false
	}
	reader := multipart.NewReader(bytes.NewReader(raw), params["boundary"])
	fields := make(map[string]string)
	hasImage := false
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return false
		}
		name := part.FormName()
		if name == "image" {
			if hasImage || strings.TrimSpace(part.FileName()) == "" {
				return false
			}
			limited := &io.LimitedReader{R: part, N: studioImageLimit + 1}
			cfg, format, err := image.DecodeConfig(limited)
			if err != nil || !slices.Contains([]string{"png", "jpeg", "webp"}, format) || part.Header.Get("Content-Type") != "image/"+format || int64(cfg.Width)*int64(cfg.Height) > 50000000 {
				return false
			}
			if _, err := io.Copy(io.Discard, limited); err != nil || limited.N == 0 {
				return false
			}
			hasImage = true
			continue
		}
		if _, exists := fields[name]; exists || part.FileName() != "" || !slices.Contains([]string{"model", "prompt", "size", "quality", "output_format", "response_format"}, name) {
			return false
		}
		value, err := io.ReadAll(io.LimitReader(part, 65537))
		if err != nil || len(value) > 65536 {
			return false
		}
		fields[name] = string(value)
	}
	req := studioRequest{Model: fields["model"], Prompt: fields["prompt"], Size: fields["size"], Quality: fields["quality"]}
	return hasImage && req.valid() && fields["output_format"] == "png" && fields["response_format"] == "b64_json"
}

var studioEditSlots = make(chan struct{}, 2)

func (h *OpenAIGatewayHandler) StudioImages(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		c.AbortWithStatus(401)
		return
	}
	editing := strings.HasSuffix(c.Request.URL.Path, "/images/edits")
	limit := int64(64 << 10)
	contentType := "application/json"
	if editing {
		select {
		case studioEditSlots <- struct{}{}:
			defer func() { <-studioEditSlots }()
		default:
			c.AbortWithStatus(429)
			return
		}
		limit += studioImageLimit
		contentType = c.GetHeader("Content-Type")
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, limit))
	if err != nil {
		c.AbortWithStatus(413)
		return
	}
	if editing {
		if !validStudioEdit(body, contentType) {
			c.AbortWithStatus(400)
			return
		}
	} else {
		req := studioRequest{Quality: "high", Size: "1024x1024", Model: "gpt-image-2"}
		if json.Unmarshal(body, &req) != nil || !req.valid() {
			c.AbortWithStatus(400)
			return
		}
		body, err = json.Marshal(gin.H{"prompt": req.Prompt, "size": req.Size, "model": req.Model, "quality": req.Quality, "n": 1, "output_format": "png", "response_format": "b64_json"})
		if err != nil {
			c.AbortWithStatus(500)
			return
		}
	}
	c.Set("studio.owner", subject.UserID)
	req := c.Request.Clone(c.Request.Context())
	req.Header.Del("Authorization")
	req.Header.Del("X-Api-Key")
	req.Header.Del("X-Goog-Api-Key")
	req.Header.Del("Cookie")
	req.Header.Del("Content-Encoding")
	req.Header.Set("Content-Type", contentType)
	req.URL.RawQuery = ""
	req.URL.RawPath = ""
	req.URL.Path = "/v1/images/generations"
	if editing {
		req.URL.Path = "/v1/images/edits"
	}
	req.RequestURI = req.URL.RequestURI()
	req.Body = httputil.NewPrereadBody(body)
	req.ContentLength = int64(len(body))
	c.Request = req
	c.Next()
}

func (h *OpenAIGatewayHandler) ForwardStudioImages(c *gin.Context) {
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key == nil || key.ID != c.GetInt64("studio.key") || key.UserID != c.GetInt64("studio.owner") ||
		key.GroupID == nil || *key.GroupID != c.GetInt64("studio.group") || key.TeamID != nil {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	c.Request.Header = http.Header{"Content-Type": {c.GetHeader("Content-Type")}}
	h.Images(c)
}
