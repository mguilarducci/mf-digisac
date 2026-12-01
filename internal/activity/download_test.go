package activity_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/mguilarducci/mf-digisac/internal/activity"
	"github.com/mguilarducci/mf-digisac/internal/digisac"
	"github.com/mguilarducci/mf-digisac/internal/testutil"
)

func TestFileOfAMessageWithoutAFileIsErrNoFile(t *testing.T) {
	for name, extra := range map[string]string{
		"no file key": "",
		"a null file": `"file":null`,
	} {
		t.Run(name, func(t *testing.T) {
			svc, _ := newService(t, testutil.Routes{messagePath: {"": msg(extra)}})
			_, err := svc.File(context.Background(), "7f8c2b1e-0000-4000-8000-000000006d31")
			if !errors.Is(err, activity.ErrNoFile) {
				t.Fatalf("err = %v, want ErrNoFile", err)
			}
		})
	}
}

// withFile is a minimal message record whose File's signed URL points to
// srv, with publicFilename name.
func withFile(srv *testutil.FileServer, name string) string {
	return msg(fmt.Sprintf(`"type":"image","file":{"id":"f1","url":%q,"name":"photo.jpg",`+
		`"publicFilename":%q,"mimetype":"image/jpeg","extension":"jpg"}`, srv.SignedURL(), name))
}

func TestFileFetchesTheSignedURLWithoutTheToken(t *testing.T) {
	files := testutil.NewFakeFileServer(t, "JPEG bytes")
	svc, _ := newService(t, testutil.Routes{messagePath: {"": withFile(files, "f1.jpg")}})

	got, err := svc.File(context.Background(), "7f8c2b1e-0000-4000-8000-000000006d31")
	if err != nil {
		t.Fatalf("File: %v", err)
	}
	defer got.Content.Close()
	content, err := io.ReadAll(got.Content)
	if err != nil {
		t.Fatalf("read content: %v", err)
	}
	if string(content) != "JPEG bytes" {
		t.Errorf("content = %q, want %q", content, "JPEG bytes")
	}
	if got.Name != "f1.jpg" {
		t.Errorf("Name = %q, want f1.jpg", got.Name)
	}
	if got.Mimetype == nil || *got.Mimetype != "image/jpeg" {
		t.Errorf("Mimetype = %v, want image/jpeg", got.Mimetype)
	}
	if auths := files.Authorizations(); !reflect.DeepEqual(auths, []string{""}) {
		t.Errorf("Authorization headers sent to the signed URL = %q, want one request without one", auths)
	}
}

func TestFileReducesThePublicFilenameToABaseName(t *testing.T) {
	for raw, want := range map[string]string{
		"f1.jpg":               "f1.jpg",
		"a/b/f1.jpg":           "f1.jpg",
		"../../.ssh/f1.jpg":    "f1.jpg",
		"/etc/f1.jpg":          "f1.jpg",
		`..\..\Windows\f1.jpg`: "f1.jpg",
		"f1.jpg/":              "f1.jpg",
		"..hidden..name.jpg":   "..hidden..name.jpg",
	} {
		t.Run(raw, func(t *testing.T) {
			files := testutil.NewFakeFileServer(t, "x")
			svc, _ := newService(t, testutil.Routes{messagePath: {"": withFile(files, raw)}})
			got, err := svc.File(context.Background(), "7f8c2b1e-0000-4000-8000-000000006d31")
			if err != nil {
				t.Fatalf("File: %v", err)
			}
			got.Content.Close()
			if got.Name != want {
				t.Errorf("Name = %q, want %q", got.Name, want)
			}
		})
	}
}

// A File the CLI cannot save is an answer it cannot read, and the signed
// URL is never fetched.
func TestFileWithoutAUsableURLOrNameIsUnexpectedResponse(t *testing.T) {
	files := testutil.NewFakeFileServer(t, "x")
	signed := files.SignedURL()
	for name, file := range map[string]string{
		"a file that is not an object": `"file":"f1"`,
		"no url":                       `"file":{"id":"f1","publicFilename":"f1.jpg"}`,
		"a url that is not http":       `"file":{"id":"f1","url":"file:///etc/passwd","publicFilename":"f1.jpg"}`,
		"no publicFilename":            fmt.Sprintf(`"file":{"id":"f1","url":%q}`, signed),
		"a publicFilename of ..":       fmt.Sprintf(`"file":{"id":"f1","url":%q,"publicFilename":".."}`, signed),
		"a publicFilename of /":        fmt.Sprintf(`"file":{"id":"f1","url":%q,"publicFilename":"/"}`, signed),
	} {
		t.Run(name, func(t *testing.T) {
			svc, _ := newService(t, testutil.Routes{messagePath: {"": msg(file)}})
			_, err := svc.File(context.Background(), "7f8c2b1e-0000-4000-8000-000000006d31")
			if !errors.Is(err, digisac.ErrUnexpectedResponse) {
				t.Fatalf("err = %v, want ErrUnexpectedResponse", err)
			}
		})
	}
	if auths := files.Authorizations(); len(auths) != 0 {
		t.Errorf("the signed URL was fetched %d times, want 0", len(auths))
	}
}

func TestFileOfAMissingMessageOrNotAMessageIsNotFound(t *testing.T) {
	for name, routes := range map[string]testutil.Routes{
		"a 404":        {},
		"an empty 200": {messagePath: {"": ""}},
		"a Comment":    {messagePath: {"": msg(`"isComment":true,"file":{"id":"f1"}`)}},
		"an Event":     {messagePath: {"": msg(`"type":"ticket","file":{"id":"f1"}`)}},
	} {
		t.Run(name, func(t *testing.T) {
			svc, _ := newService(t, routes)
			_, err := svc.File(context.Background(), "7f8c2b1e-0000-4000-8000-000000006d31")
			if !errors.Is(err, digisac.ErrNotFound) {
				t.Fatalf("err = %v, want ErrNotFound", err)
			}
		})
	}
}

// An expired or refused signature is an API error, and the error never
// shows the signature.
func TestFileRefusedByTheStorageHostIsAnAPIErrorWithoutTheSignature(t *testing.T) {
	files := testutil.NewFakeFileServer(t, "x")
	expired := strings.Replace(files.SignedURL(), "signature=", "signature=expired_", 1)
	body := msg(fmt.Sprintf(`"file":{"id":"f1","url":%q,"publicFilename":"f1.jpg"}`, expired))
	svc, _ := newService(t, testutil.Routes{messagePath: {"": body}})

	_, err := svc.File(context.Background(), "7f8c2b1e-0000-4000-8000-000000006d31")
	if !errors.Is(err, digisac.ErrAPI) {
		t.Fatalf("err = %v, want ErrAPI", err)
	}
	if strings.Contains(err.Error(), "expired_") {
		t.Errorf("err = %q, shows the signed URL's query", err)
	}
}
