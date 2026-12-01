package activity

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/mguilarducci/mf-digisac/internal/digisac"
)

// ErrNoFile is a Message that has no File to download.
var ErrNoFile = errors.New("no file")

// Download is a Message's File, opened for reading: the name to save it
// under, its mimetype, and its content, which the caller must close.
type Download struct {
	// Name is the API's public file name reduced to a base name, so it
	// never holds a "/" or "\" and is never "." or "..".
	Name     string
	Mimetype *string
	Content  io.ReadCloser
}

func (s *service) File(ctx context.Context, id string) (Download, error) {
	d, err := s.file(ctx, id)
	if err != nil {
		return Download{}, fmt.Errorf("download message %s: %w", id, err)
	}
	return d, nil
}

func (s *service) file(ctx context.Context, id string) (Download, error) {
	w, err := s.get(ctx, id)
	if err != nil {
		return Download{}, err
	}
	if !messageRecords.Keeps(w) {
		return Download{}, fmt.Errorf("%w: the record is not a message", digisac.ErrNotFound)
	}
	if w.File.Malformed() {
		return Download{}, fmt.Errorf("%w: the file is not an object", digisac.ErrUnexpectedResponse)
	}
	f, ok := w.File.Get()
	if !ok {
		return Download{}, ErrNoFile
	}
	signed, ok := f.URL.Get()
	if !ok || signed == "" {
		return Download{}, fmt.Errorf("%w: the file has no url", digisac.ErrUnexpectedResponse)
	}
	name, ok := baseName(f.PublicFilename.Value())
	if !ok {
		return Download{}, fmt.Errorf("%w: the file has no usable publicFilename", digisac.ErrUnexpectedResponse)
	}
	content, err := s.src.DownloadFile(ctx, signed)
	if err != nil {
		return Download{}, fmt.Errorf("fetch file: %w", err)
	}
	return Download{Name: name, Mimetype: f.Mimetype.Ptr(), Content: content}, nil
}

// baseName reduces raw to its last path element, with "\" read as a
// separator too, so the name cannot leave the directory it is saved in. It
// is false when nothing usable is left.
func baseName(raw string) (string, bool) {
	name := path.Base(strings.ReplaceAll(raw, `\`, "/"))
	switch name {
	case ".", "..", "/":
		return "", false
	}
	return name, true
}
