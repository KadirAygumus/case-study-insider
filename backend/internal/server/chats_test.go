package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/chat"
)

const (
	chatID       = "0123456789abcdef0123456789abcdef"
	chatMessages = `"messages":[{"from":"marketer","text":"İndirim","unanswered":"stopped"},{"from":"assistant","text":"Hangi kanal?","question":true,"suspicious":true}]`
)

type fakeChats struct {
	err   error
	none  bool
	saved chat.Chat
	calls []string
}

func (f *fakeChats) answer(call string) (chat.Chat, error) {
	f.calls = append(f.calls, call)
	return f.saved, f.err
}

func (f *fakeChats) Save(_ context.Context, c chat.Chat) error {
	f.saved = c
	_, err := f.answer("save " + c.ID)
	return err
}

func (f *fakeChats) Get(_ context.Context, id string) (chat.Chat, error) {
	return f.answer("get " + id)
}

func (f *fakeChats) OfCampaign(_ context.Context, id int64) (chat.Chat, error) {
	return f.answer(fmt.Sprintf("of campaign %d", id))
}

func (f *fakeChats) Unfinished(_ context.Context, limit int) ([]chat.Chat, error) {
	c, err := f.answer(fmt.Sprintf("unfinished %d", limit))
	if err != nil || f.none {
		return nil, err
	}
	return []chat.Chat{c}, nil
}

func sendChat(store chat.Store, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	New(Parts{Chats: store}).ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestChatIsSavedAndRead(t *testing.T) {
	store := &fakeChats{}
	want := `{"id":"` + chatID + `","campaign_id":12,` + chatMessages + `}`
	checkResponse(t, sendChat(store, http.MethodPut, "/chats/"+chatID, `{"campaign_id":12,`+chatMessages+`}`), http.StatusOK, want)
	checkResponse(t, sendChat(store, http.MethodGet, "/chats/"+chatID, ""), http.StatusOK, want)
	checkResponse(t, sendChat(store, http.MethodGet, "/campaigns/12/chat", ""), http.StatusOK, want)

	if got := strings.Join(store.calls, ", "); got != "save "+chatID+", get "+chatID+", of campaign 12" {
		t.Errorf("calls = %s", got)
	}
}

func TestUnfinishedChatsAreListedByTheirRequest(t *testing.T) {
	store := &fakeChats{saved: chat.Chat{ID: chatID, CreatedAt: time.Date(2026, 12, 30, 5, 0, 0, 0, time.UTC),
		Messages: []chat.Message{{From: chat.Marketer, Text: "İndirim"}, {From: chat.Assistant, Text: "Hangi kanal?"}}}}
	checkResponse(t, sendChat(store, http.MethodGet, "/chats", ""), http.StatusOK,
		`{"chats":[{"id":"`+chatID+`","request":"İndirim","created_at":"2026-12-30T05:00:00Z"}]}`)
	store.none = true
	checkResponse(t, sendChat(store, http.MethodGet, "/chats", ""), http.StatusOK, `{"chats":[]}`)

	if store.calls[0] != "unfinished 20" {
		t.Errorf("calls = %v", store.calls)
	}
}

func TestBadChatIsNotSaved(t *testing.T) {
	for _, tt := range []struct {
		name, id, body string
		status         int
		want           string
	}{
		{"bad id", "12", `{` + chatMessages + `}`, http.StatusBadRequest, "32 characters"},
		{"no messages", chatID, `{"messages":[]}`, http.StatusBadRequest, "messages is empty"},
		{"unknown field", chatID, `{"approve":true,` + chatMessages + `}`, http.StatusBadRequest, "unknown field"},
		{"too large", chatID, strings.Repeat(" ", 513*1024), http.StatusRequestEntityTooLarge, "512 KB"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeChats{}
			rec := sendChat(store, http.MethodPut, "/chats/"+tt.id, tt.body)
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.want) || len(store.calls) != 0 {
				t.Errorf("status %d with %s after %v, want %d with %q", rec.Code, rec.Body, store.calls, tt.status, tt.want)
			}
		})
	}
}

func TestChatErrors(t *testing.T) {
	for _, tt := range []struct {
		err    error
		status int
		want   string
	}{
		{chat.ErrNotFound, http.StatusNotFound, `{"error":"chat not found"}`},
		{chat.ErrUnknownCampaign, http.StatusUnprocessableEntity, `{"error":"the campaign of this chat doesn't exist"}`},
		{errors.New("password=secret"), http.StatusInternalServerError, `{"error":"could not save or read the chat"}`},
	} {
		store := &fakeChats{err: fmt.Errorf("wrapped: %w", tt.err)}
		checkResponse(t, sendChat(store, http.MethodPut, "/chats/"+chatID, `{`+chatMessages+`}`), tt.status, tt.want)
		checkResponse(t, sendChat(store, http.MethodGet, "/chats/"+chatID, ""), tt.status, tt.want)
		checkResponse(t, sendChat(store, http.MethodGet, "/campaigns/12/chat", ""), tt.status, tt.want)
		checkResponse(t, sendChat(store, http.MethodGet, "/chats", ""), tt.status, tt.want)
	}
}
