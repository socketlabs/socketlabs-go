package core

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/socketlabs/socketlabs-go/injectionapi/core/serialization"
	"github.com/socketlabs/socketlabs-go/injectionapi/message"
)

func TestAttachmentContent(t *testing.T) {
	attachments := []message.Attachment{
		{Name: "one.txt", MimeType: "text/plain", Content: []byte("first file")},
		{Name: "two.png", MimeType: "image/png", Content: []byte{0x89, 0x50, 0x00, 0xff}},
	}
	factory := InjectionRequestFactory{}
	requests := map[string]serialization.InjectionRequestJson{
		"basic": factory.GenerateBasicRequest(&message.BasicMessage{Attachments: attachments}),
		"bulk":  factory.GenerateBulkRequest(&message.BulkMessage{Attachments: attachments}),
	}
	for kind, request := range requests {
		payload, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		var decoded serialization.InjectionRequestJson
		if err := json.Unmarshal(payload, &decoded); err != nil {
			t.Fatal(err)
		}
		if len(decoded.Messages) != 1 || len(decoded.Messages[0].Attachments) != len(attachments) {
			t.Fatalf("%s: expected one message with two attachments", kind)
		}
		for i, got := range decoded.Messages[0].Attachments {
			want := attachments[i]
			if got.Name != want.Name || got.ContentType != want.MimeType {
				t.Errorf("%s: unexpected metadata for attachment %d", kind, i)
			}
			if got.Content == nil || !bytes.Equal(*got.Content, want.Content) {
				t.Errorf("%s: wrong content for %s", kind, want.Name)
			}
		}
	}
}
