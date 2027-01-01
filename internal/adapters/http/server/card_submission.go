package server

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	headshotUploadField = "headshot_upload"
	profileUploadField  = "profile_upload"
)

type cardSubmission struct {
	fields  map[string]string
	uploads catalogue.PortraitUploads
}

// field gives the posted value of a field, and nil for a field that the form does not have.
func (c cardSubmission) field(name string) *string {
	value, ok := c.fields[name]
	if !ok {
		return nil
	}
	return &value
}

func (c cardSubmission) sheetAndInventory() (world.CardSheet, []string) {
	return world.CardSheet{
		Name:            c.fields["name"],
		Description:     c.fields["description"],
		Personality:     c.fields["personality"],
		Scenario:        c.fields["scenario"],
		ExampleDialogue: c.fields["example_dialogue"],
		Secrets:         c.fields["secrets"],
		ProfileImage:    c.fields["profile_image"],
		HeadshotImage:   c.fields["headshot_image"],
	}, world.CleanInventory(c.fields["inventory"])
}

func (s *server) readCardSubmission(w http.ResponseWriter, r *http.Request, words httpkit.Words) (cardSubmission, bool) {
	fields := map[string]string{}
	var uploads catalogue.PortraitUploads
	r.Body = http.MaxBytesReader(w, r.Body, catalogue.CardFormBodyLimitBytes)
	mr, err := r.MultipartReader()
	if err != nil {
		s.writeCardFormError(w, words, fields["name"], err)
		return cardSubmission{}, false
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			s.writeCardFormError(w, words, fields["name"], err)
			return cardSubmission{}, false
		}
		readErr := readMultipartPart(part, fields, &uploads)
		_ = part.Close()
		if readErr != nil {
			s.writeCardFormError(w, words, fields["name"], readErr)
			return cardSubmission{}, false
		}
	}
	return cardSubmission{fields: fields, uploads: uploads}, true
}

func readMultipartPart(part *multipart.Part, fields map[string]string, uploads *catalogue.PortraitUploads) error {
	name := part.FormName()
	if name == "" {
		return nil
	}
	data, err := io.ReadAll(part)
	if err != nil {
		return err
	}
	switch name {
	case headshotUploadField:
		if !isEmptyUnchosenFile(part, data) {
			uploads.Headshot = &catalogue.PortraitUpload{Data: data}
		}
	case profileUploadField:
		if !isEmptyUnchosenFile(part, data) {
			uploads.Profile = &catalogue.PortraitUpload{Data: data}
		}
	default:
		fields[name] = string(data)
	}
	return nil
}

// Browsers send an empty part with filename="" for an untouched file input.
func isEmptyUnchosenFile(part *multipart.Part, data []byte) bool {
	if len(data) != 0 {
		return false
	}
	_, params, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
	if err != nil {
		return false
	}
	filename, hasFilename := params["filename"]
	return hasFilename && filename == ""
}

func (s *server) writeCardFormError(w http.ResponseWriter, words httpkit.Words, item string, err error) {
	prefix := wordsPrefix(words, item)

	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		msg := fmt.Sprintf("The form is larger than %d MB. Each image can be up to %d MB.",
			catalogue.CardFormBodyLimitBytes/(1024*1024),
			catalogue.MaxImageBytes/(1024*1024))
		s.Ledger.WriteRejected(http.StatusRequestEntityTooLarge)
		httpkit.Fragment(w, http.StatusRequestEntityTooLarge, prefix+": "+msg)
		return
	}
	s.Ledger.WriteRejected(http.StatusBadRequest)
	httpkit.Fragment(w, http.StatusBadRequest, prefix+": The form could not be read.")
}
