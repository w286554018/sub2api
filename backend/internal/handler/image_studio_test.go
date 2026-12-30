package handler

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/textproto"
	"testing"
)

func TestStudioEditUpload(t *testing.T) {
	var source bytes.Buffer
	if err := png.Encode(&source, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		data  []byte
		extra string
		want  bool
	}{
		{"png", source.Bytes(), "", true},
		{"fake", []byte("bad"), "", false},
		{"override", source.Bytes(), "n", false},
		{"remote", source.Bytes(), "image_url", false},
		{"duplicate", source.Bytes(), "model", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			for name, value := range map[string]string{"prompt": "edit", "model": "gpt-image-2", "quality": "high", "size": "1024x1024", "output_format": "png", "response_format": "b64_json"} {
				if err := form.WriteField(name, value); err != nil {
					t.Fatal(err)
				}
			}
			part, err := form.CreatePart(textproto.MIMEHeader{"Content-Disposition": {`form-data; name="image"; filename="in.png"`}, "Content-Type": {"image/png"}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(tc.data); err != nil {
				t.Fatal(err)
			}
			if tc.extra != "" {
				if err := form.WriteField(tc.extra, "2"); err != nil {
					t.Fatal(err)
				}
			}
			if err := form.Close(); err != nil {
				t.Fatal(err)
			}
			if validStudioEdit(body.Bytes(), form.FormDataContentType()) != tc.want {
				t.Fatal("unexpected upload validation result")
			}
		})
	}
}
