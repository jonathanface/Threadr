package api

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ctxkey "Threadr/ctxkeys"
	"Threadr/daos"

	"github.com/gorilla/mux"
)

func init() {
	SetupTestSession()
}

// createTestImage creates a small 100x100 test PNG image.
func createTestImage() *bytes.Buffer {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	buf := new(bytes.Buffer)
	png.Encode(buf, img)
	return buf
}

func TestUploadPortraitEndpoint_MissingStoryID(t *testing.T) {
	req := createTestRequestWithSession("POST", "/upload//assoc123", nil)
	req = mux.SetURLVars(req, map[string]string{
		"story":       "",
		"association": "assoc123",
	})

	rr := httptest.NewRecorder()
	UploadPortraitEndpoint(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", rr.Code)
	}
}

func TestUploadPortraitEndpoint_MissingAssociationID(t *testing.T) {
	req := createTestRequestWithSession("POST", "/upload/story123/", nil)
	req = mux.SetURLVars(req, map[string]string{
		"story":       "story123",
		"association": "",
	})

	rr := httptest.NewRecorder()
	UploadPortraitEndpoint(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", rr.Code)
	}
}

func TestUploadPortraitEndpoint_MissingAssociationType(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	imgBuf := createTestImage()
	part, _ := writer.CreateFormFile("file", "test.png")
	part.Write(imgBuf.Bytes())
	writer.Close()

	req := createTestRequestWithSession("POST", "/upload/story123/assoc123", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req = mux.SetURLVars(req, map[string]string{
		"story":       "story123",
		"association": "assoc123",
	})

	rr := httptest.NewRecorder()
	UploadPortraitEndpoint(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d. Body: %s", rr.Code, rr.Body.String())
	}
}

func TestUploadPortraitEndpoint_MissingFile(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.Close()

	req := createTestRequestWithSession("POST", "/upload/story123/assoc123?type=character", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req = mux.SetURLVars(req, map[string]string{
		"story":       "story123",
		"association": "assoc123",
	})

	rr := httptest.NewRecorder()
	UploadPortraitEndpoint(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", rr.Code)
	}
}

func TestUploadPortraitEndpoint_InvalidFileType(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Create a text file instead of an image
	part, _ := writer.CreateFormFile("file", "test.txt")
	part.Write([]byte("This is not an image"))
	writer.Close()

	req := createTestRequestWithSession("POST", "/upload/story123/assoc123?type=character", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req = mux.SetURLVars(req, map[string]string{
		"story":       "story123",
		"association": "assoc123",
	})

	rr := httptest.NewRecorder()
	UploadPortraitEndpoint(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for invalid file type, got %d. Body: %s", rr.Code, rr.Body.String())
	}
}

func TestUploadPortraitEndpoint_NoDAO(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	imgBuf := createTestImage()
	part, _ := writer.CreateFormFile("file", "test.png")
	part.Write(imgBuf.Bytes())
	writer.Close()

	req := createTestRequestWithSession("POST", "/upload/story123/assoc123?type=character", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req = mux.SetURLVars(req, map[string]string{
		"story":       "story123",
		"association": "assoc123",
	})
	// No DAO in context

	rr := httptest.NewRecorder()
	UploadPortraitEndpoint(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", rr.Code)
	}
}

func TestUploadPortraitEndpoint_AssociationNotFound(t *testing.T) {
	mockDAO := daos.NewMockDAO()
	mockDAO.MockUpdateAssociationPortraitEntryInDB = func(_, _, _, _, _ string) error {
		return sql.ErrNoRows
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	imgBuf := createTestImage()
	part, _ := writer.CreateFormFile("file", "test.png")
	part.Write(imgBuf.Bytes())
	writer.Close()

	req := createTestRequestWithSession("POST", "/upload/story123/assoc123?type=character", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req = mux.SetURLVars(req, map[string]string{
		"story":       "story123",
		"association": "assoc123",
	})
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))

	rr := httptest.NewRecorder()
	UploadPortraitEndpoint(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d. Body: %s", rr.Code, rr.Body.String())
	}
}

func TestUploadPortraitEndpoint_EditAssociationError(t *testing.T) {
	mockDAO := daos.NewMockDAO()
	mockDAO.MockUpdateAssociationPortraitEntryInDB = func(_, _, _, _, _ string) error {
		return errors.New("database error")
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	imgBuf := createTestImage()
	part, _ := writer.CreateFormFile("file", "test.png")
	part.Write(imgBuf.Bytes())
	writer.Close()

	req := createTestRequestWithSession("POST", "/upload/story123/assoc123?type=character", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req = mux.SetURLVars(req, map[string]string{
		"story":       "story123",
		"association": "assoc123",
	})
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))

	rr := httptest.NewRecorder()
	UploadPortraitEndpoint(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", rr.Code)
	}
}

// associationPortraitFilenames is the naming contract downstream code depends on:
//   - the lightbox fallback relies on empty portrait_original to mean "no original"
//   - the replacement delete deletes "<base>.<ext>" AND "<base>_original.<ext>" by name
//
// Breaking the format silently would orphan S3 objects on replace and prevent
// the full-size overlay from showing originals.
func TestAssociationPortraitFilenames(t *testing.T) {
	cases := []struct {
		name            string
		email           string
		storyOrSeriesID string
		associationID   string
		associationType string
		ext             string
		wantScaled      string
		wantOriginal    string
	}{
		{
			name:            "lowercase_email_untouched",
			email:           "jface@example.com",
			storyOrSeriesID: "story-1",
			associationID:   "assoc-1",
			associationType: "character",
			ext:             ".jpg",
			wantScaled:      "jface-example.com_story-1_assoc-1_character.jpg",
			wantOriginal:    "jface-example.com_story-1_assoc-1_character_original.jpg",
		},
		{
			name:            "uppercase_email_lowercased",
			email:           "JFace@Example.com",
			storyOrSeriesID: "s2",
			associationID:   "a2",
			associationType: "place",
			ext:             ".png",
			wantScaled:      "jface-example.com_s2_a2_place.png",
			wantOriginal:    "jface-example.com_s2_a2_place_original.png",
		},
		{
			name:            "original_suffix_comes_before_extension",
			email:           "a@b.c",
			storyOrSeriesID: "s",
			associationID:   "a",
			associationType: "event",
			ext:             ".gif",
			wantScaled:      "a-b.c_s_a_event.gif",
			wantOriginal:    "a-b.c_s_a_event_original.gif",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotScaled, gotOriginal := associationPortraitFilenames(
				tc.email, tc.storyOrSeriesID, tc.associationID, tc.associationType, tc.ext,
			)
			if gotScaled != tc.wantScaled {
				t.Errorf("scaled: got %q, want %q", gotScaled, tc.wantScaled)
			}
			if gotOriginal != tc.wantOriginal {
				t.Errorf("original: got %q, want %q", gotOriginal, tc.wantOriginal)
			}
			// The core invariant: originals and scaled share a base and differ
			// only by the _original suffix before the extension. If this ever
			// drifts, the replace-and-delete flow silently orphans S3 objects.
			if !strings.HasSuffix(gotOriginal, "_original"+tc.ext) {
				t.Errorf("original filename %q must end in _original%s", gotOriginal, tc.ext)
			}
		})
	}
}
