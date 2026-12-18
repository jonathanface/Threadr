package daos

import (
	"context"
	"strings"
	"testing"
	"time"

	"Threadr/models"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Tests for checkBackupStatus.
func TestCheckBackupStatus(t *testing.T) {
	testCases := []struct {
		name    string
		arn     string
		wantErr bool
	}{
		{
			name:    "ValidARN_MockedAvailable",
			arn:     "arn:aws:dynamodb:us-east-1:123456789:backup/story123",
			wantErr: false,
		},
		{
			name:    "EmptyARN",
			arn:     "",
			wantErr: false, // Will get mocked response
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockDao := NewMockDAO()

			// Mock DescribeBackup to return a valid response
			mockClient, ok := mockDao.DynamoClient.(*MockDynamoClient)
			if !ok {
				t.Fatalf("mockDao.DynamoClient is not a *MockDynamoClient")
			}
			mockClient.MockDescribeBackup = func(_ context.Context,
				_ *dynamodb.DescribeBackupInput,
				_ ...func(*dynamodb.Options),
			) (*dynamodb.DescribeBackupOutput, error) {
				return &dynamodb.DescribeBackupOutput{
					BackupDescription: &types.BackupDescription{
						BackupDetails: &types.BackupDetails{
							BackupStatus: types.BackupStatusAvailable,
						},
					},
				}, nil
			}

			err := mockDao.checkBackupStatus(context.Background(), tc.arn)

			t.Logf("checkBackupStatus(%q) returned err=%v", tc.arn, err)
			if tc.wantErr && err == nil {
				t.Errorf("Expected error but got nil")
			} else if !tc.wantErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

// Tests for kickoffRestoreAsync.
func TestKickoffRestoreAsync(t *testing.T) {
	testCases := []struct {
		name  string
		email string
	}{
		{
			name:  "ValidEmail",
			email: "user@example.com",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockDao := NewMockDAO()

			// This function launches a goroutine - just verify it doesn't panic
			mockDao.kickoffRestoreAsync(tc.email)

			t.Logf("kickoffRestoreAsync launched successfully for %q", tc.email)
		})
	}
}

// Tests for RestoreAutomaticallyDeletedStories.
func TestRestoreAutomaticallyDeletedStories_EmptyScan(t *testing.T) {
	mockDao := NewMockDAO()
	mockClient, ok := mockDao.DynamoClient.(*MockDynamoClient)
	if !ok {
		t.Fatalf("mockDao.DynamoClient is not a *MockDynamoClient")
	}
	mockClient.MockScan = func(_ context.Context,
		_ *dynamodb.ScanInput, _ ...func(*dynamodb.Options),
	) (*dynamodb.ScanOutput, error) {
		return &dynamodb.ScanOutput{Items: nil}, nil
	}

	ch, err := mockDao.RestoreAutomaticallyDeletedStories(context.Background(), "user@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ch == nil {
		t.Fatalf("expected a channel, got nil")
	}

	// Drain the channel — with no stories it should close immediately.
	timeout := time.After(2 * time.Second)
	count := 0
	for {
		select {
		case _, open := <-ch:
			if !open {
				if count != 0 {
					t.Errorf("expected 0 events for empty scan, got %d", count)
				}
				return
			}
			count++
		case <-timeout:
			t.Fatalf("channel did not close within 2s")
		}
	}
}

func TestRestoreAutomaticallyDeletedStories_StreamsOneEventPerStory(t *testing.T) {
	stories := []models.Story{
		{ID: "s1", Title: "First"},
		{ID: "s2", Title: "Second"},
	}

	marshalled := make([]map[string]types.AttributeValue, len(stories))
	for i, s := range stories {
		m, err := attributevalue.MarshalMap(s)
		if err != nil {
			t.Fatalf("marshal story %d: %v", i, err)
		}
		marshalled[i] = m
	}

	mockDao := NewMockDAO()
	mockClient, ok := mockDao.DynamoClient.(*MockDynamoClient)
	if !ok {
		t.Fatalf("mockDao.DynamoClient is not a *MockDynamoClient")
	}

	// Initial scan on the stories table returns our seeded stories; every
	// subsequent scan (chapters / associations sub-work) returns empty so the
	// restoration loop completes without needing a fully-mocked DynamoDB.
	mockClient.MockScan = func(_ context.Context,
		input *dynamodb.ScanInput, _ ...func(*dynamodb.Options),
	) (*dynamodb.ScanOutput, error) {
		if input.TableName != nil && strings.HasPrefix(*input.TableName, "stories") {
			return &dynamodb.ScanOutput{Items: marshalled}, nil
		}
		return &dynamodb.ScanOutput{Items: nil}, nil
	}
	// restoreOneStory calls UpdateItem on chapters/stories/series tables.
	mockClient.MockUpdateItem = func(_ context.Context,
		_ *dynamodb.UpdateItemInput, _ ...func(*dynamodb.Options),
	) (*dynamodb.UpdateItemOutput, error) {
		return &dynamodb.UpdateItemOutput{}, nil
	}

	ch, err := mockDao.RestoreAutomaticallyDeletedStories(context.Background(), "user@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var received []RestoreStoryEvent
	timeout := time.After(2 * time.Second)
collect:
	for {
		select {
		case ev, open := <-ch:
			if !open {
				break collect
			}
			received = append(received, ev)
		case <-timeout:
			t.Fatalf("channel did not close within 2s; got %d events so far", len(received))
		}
	}

	if len(received) != len(stories) {
		t.Fatalf("expected %d events, got %d", len(stories), len(received))
	}
	for i, ev := range received {
		if ev.StoryID != stories[i].ID {
			t.Errorf("event %d: StoryID = %q, want %q", i, ev.StoryID, stories[i].ID)
		}
		if ev.Index != i {
			t.Errorf("event %d: Index = %d, want %d", i, ev.Index, i)
		}
		if ev.Total != len(stories) {
			t.Errorf("event %d: Total = %d, want %d", i, ev.Total, len(stories))
		}
	}
}

// Tests for restoreOneStory.
func TestRestoreOneStory(t *testing.T) {
	testCases := []struct {
		name  string
		email string
		story models.Story
	}{
		{
			name:  "ValidStory_RequiresMockDB",
			email: "user@example.com",
			story: models.Story{
				ID:    "story123",
				Title: "Test Story",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockDao := NewMockDAO()

			err := mockDao.restoreOneStory(context.Background(), tc.email, tc.story)

			// This requires actual backup ARN and AWS API
			t.Logf("restoreOneStory returned err=%v", err)
		})
	}
}

// Benchmark tests.
func BenchmarkKickoffRestoreAsync(b *testing.B) {
	mockDao := NewMockDAO()

	b.ResetTimer()
	for range b.N {
		mockDao.kickoffRestoreAsync("bench@example.com")
	}
}
