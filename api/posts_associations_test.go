package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	ctxkey "Threadr/ctxkeys"
	"Threadr/daos"
	"Threadr/models"

	"github.com/aws/smithy-go"
	"github.com/gorilla/mux"
)

func init() {
	SetupTestSession()
}

func TestCreateAssociationsEndpoint_Success(t *testing.T) {
	mockDAO := daos.NewMockDAO()
	mockDAO.MockGetStoryOrSeriesAssociationThumbnails = func(_, _ string) ([]*models.SimplifiedAssociation, error) {
		// Return less than max to allow creation
		return []*models.SimplifiedAssociation{
			{ID: "existing1", Name: "Existing Character"},
		}, nil
	}
	mockDAO.MockIsStoryInASeries = func(_ string, _ string) (string, error) {
		return "", nil // Not in a series
	}
	mockDAO.MockWriteAssociations = func(email, _ string, _ []*models.Association) error {
		if email != "test@example.com" {
			t.Errorf("Expected email test@example.com, got %s", email)
		}
		return nil
	}

	associations := []*models.Association{
		{ID: "assoc1", Name: "Character 1", Type: "character"},
		{ID: "", Name: "Character 2", Type: "character"}, // Should get UUID assigned
	}
	body, _ := json.Marshal(associations)

	req := httptest.NewRequest(http.MethodPost, "/api/story/story123/associations", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"storyID": "story123"})
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.Subscriber, true))
	req = AddSessionCookieToRequest(req, "test@example.com")

	w := httptest.NewRecorder()

	CreateAssociationsEndpoint(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status OK, got %d. Body: %s", w.Code, w.Body.String())
		return
	}

	var response []*models.Association
	err := json.NewDecoder(w.Body).Decode(&response)
	if err != nil {
		t.Errorf("Failed to decode response: %v", err)
		return
	}
	if len(response) != 2 {
		t.Errorf("Expected 2 associations, got %d", len(response))
	}
	// Check that empty ID was filled
	if response[1].ID == "" {
		t.Errorf("Expected second association to have ID assigned, got empty")
	}
}

func TestCreateAssociationsEndpoint_NonSubscriber(t *testing.T) {
	mockDAO := daos.NewMockDAO()
	mockDAO.MockIsStoryInASeries = func(_ string, _ string) (string, error) {
		return "", nil
	}
	mockDAO.MockWriteAssociations = func(_, _ string, _ []*models.Association) error {
		return nil
	}

	associations := []*models.Association{
		{ID: "assoc1", Name: "Character 1", Type: "character"},
	}
	body, _ := json.Marshal(associations)

	req := httptest.NewRequest(http.MethodPost, "/api/story/story123/associations", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"storyID": "story123"})
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.Subscriber, false))
	req = AddSessionCookieToRequest(req, "test@example.com")

	w := httptest.NewRecorder()

	CreateAssociationsEndpoint(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status OK, got %d", w.Code)
	}
}

// Guards against reintroduction of a per-story association cap on free
// users. Builds a batch well past the old 10-item limit and expects every
// association to be written for a non-subscriber.
func TestCreateAssociationsEndpoint_NonSubscriberNoCap(t *testing.T) {
	const batchSize = 15

	mockDAO := daos.NewMockDAO()
	mockDAO.MockIsStoryInASeries = func(_ string, _ string) (string, error) {
		return "", nil
	}
	var written []*models.Association
	mockDAO.MockWriteAssociations = func(_, _ string, in []*models.Association) error {
		written = append(written, in...)
		return nil
	}

	associations := make([]*models.Association, batchSize)
	for i := range associations {
		associations[i] = &models.Association{
			ID:   "a" + string(rune('A'+i)),
			Name: "Character " + string(rune('A'+i)),
			Type: "character",
		}
	}
	body, _ := json.Marshal(associations)

	req := httptest.NewRequest(http.MethodPost, "/api/story/story123/associations", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"storyID": "story123"})
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.Subscriber, false))
	req = AddSessionCookieToRequest(req, "test@example.com")

	w := httptest.NewRecorder()
	CreateAssociationsEndpoint(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status OK, got %d. Body: %s", w.Code, w.Body.String())
	}
	if len(written) != batchSize {
		t.Errorf("Expected %d associations written, got %d", batchSize, len(written))
	}
}

func TestCreateAssociationsEndpoint_NoSession(t *testing.T) {
	mockDAO := daos.NewMockDAO()

	associations := []*models.Association{{ID: "assoc1", Name: "Character 1"}}
	body, _ := json.Marshal(associations)

	req := httptest.NewRequest(http.MethodPost, "/api/story/story123/associations", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"storyID": "story123"})
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))

	w := httptest.NewRecorder()

	CreateAssociationsEndpoint(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status InternalServerError, got %d", w.Code)
	}
}

func TestCreateAssociationsEndpoint_MissingStoryID(t *testing.T) {
	mockDAO := daos.NewMockDAO()

	associations := []*models.Association{{ID: "assoc1", Name: "Character 1"}}
	body, _ := json.Marshal(associations)

	req := httptest.NewRequest(http.MethodPost, "/api/story//associations", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"storyID": ""})
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))
	req = AddSessionCookieToRequest(req, "test@example.com")

	w := httptest.NewRecorder()

	CreateAssociationsEndpoint(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status BadRequest, got %d", w.Code)
	}
}

func TestCreateAssociationsEndpoint_NoDAO(t *testing.T) {
	associations := []*models.Association{{ID: "assoc1", Name: "Character 1"}}
	body, _ := json.Marshal(associations)

	req := httptest.NewRequest(http.MethodPost, "/api/story/story123/associations", bytes.NewReader(body))
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.Subscriber, true))
	req = mux.SetURLVars(req, map[string]string{"storyID": "story123"})
	req = AddSessionCookieToRequest(req, "test@example.com")

	w := httptest.NewRecorder()

	CreateAssociationsEndpoint(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status InternalServerError, got %d", w.Code)
	}
}

func TestCreateAssociationsEndpoint_InvalidJSON(t *testing.T) {
	mockDAO := daos.NewMockDAO()

	req := httptest.NewRequest(http.MethodPost, "/api/story/story123/associations", bytes.NewReader([]byte("invalid")))
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.Subscriber, true))
	req = mux.SetURLVars(req, map[string]string{"storyID": "story123"})
	req = AddSessionCookieToRequest(req, "test@example.com")

	w := httptest.NewRecorder()

	CreateAssociationsEndpoint(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status BadRequest, got %d", w.Code)
	}
}

func TestCreateAssociationsEndpoint_GetAssociationError(t *testing.T) {
	mockDAO := daos.NewMockDAO()
	mockDAO.MockGetStoryOrSeriesAssociationThumbnails = func(_, _ string) ([]*models.SimplifiedAssociation, error) {
		return nil, daos.ErrMockDAO
	}

	associations := []*models.Association{{ID: "assoc1", Name: "Character 1"}}
	body, _ := json.Marshal(associations)

	req := httptest.NewRequest(http.MethodPost, "/api/story/story123/associations", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"storyID": "story123"})
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.Subscriber, false))
	req = AddSessionCookieToRequest(req, "test@example.com")

	w := httptest.NewRecorder()

	CreateAssociationsEndpoint(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status InternalServerError, got %d", w.Code)
	}
}

func TestCreateAssociationsEndpoint_AWSError(t *testing.T) {
	mockDAO := daos.NewMockDAO()
	mockDAO.MockIsStoryInASeries = func(_ string, _ string) (string, error) {
		return "", nil
	}
	mockDAO.MockWriteAssociations = func(_, _ string, _ []*models.Association) error {
		return &smithy.OperationError{
			ServiceID:     "DynamoDB",
			OperationName: "PutItem",
			Err:           daos.ErrMockDAO,
		}
	}

	associations := []*models.Association{{ID: "assoc1", Name: "Character 1"}}
	body, _ := json.Marshal(associations)

	req := httptest.NewRequest(http.MethodPost, "/api/story/story123/associations", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"storyID": "story123"})
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.DAO, mockDAO))
	req = req.WithContext(context.WithValue(req.Context(), ctxkey.Subscriber, true))
	req = AddSessionCookieToRequest(req, "test@example.com")

	w := httptest.NewRecorder()

	CreateAssociationsEndpoint(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status InternalServerError, got %d", w.Code)
	}
}
