package queries

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/chat"
)

var firstMessage = chat.Message{From: chat.Marketer, Text: "%30 \"indirim\" gönder"}

func newChatID(letter string) string { return strings.Repeat(letter, 32) }

func saveChat(t *testing.T, store *ChatStore, c chat.Chat) {
	t.Helper()
	if err := store.Save(t.Context(), c); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
}

func TestChatGrowsAndKeepsItsCampaign(t *testing.T) {
	db := testdb.New(t)
	store := NewChatStore(db)
	campaign := create(t, NewCampaignStore(db))
	id := newChatID("a")
	saveChat(t, store, chat.Chat{ID: id, Messages: []chat.Message{firstMessage}})
	saveChat(t, store, chat.Chat{ID: newChatID("b"), Messages: []chat.Message{{From: chat.Marketer, Text: "other"}}})
	started, err := store.Get(t.Context(), id)
	if err != nil || started.CampaignID != nil || started.CreatedAt.IsZero() {
		t.Fatalf("Get() = %+v, %v", started, err)
	}

	all := []chat.Message{firstMessage, {From: chat.Assistant, Text: "Hangi kanal?", Question: true, Suspicious: true}, {From: chat.Marketer, Text: "SMS", Unanswered: chat.Failed}}
	saveChat(t, store, chat.Chat{ID: id, CampaignID: &campaign.ID, Messages: all[:2]})
	// A late save that doesn't know about the campaign yet.
	saveChat(t, store, chat.Chat{ID: id, Messages: all})

	for name, read := range map[string]func() (chat.Chat, error){
		"Get":        func() (chat.Chat, error) { return store.Get(t.Context(), id) },
		"OfCampaign": func() (chat.Chat, error) { return store.OfCampaign(t.Context(), campaign.ID) },
	} {
		got, err := read()
		if err != nil {
			t.Fatalf("%s() error = %v", name, err)
		}
		if got.ID != id || got.CampaignID == nil || *got.CampaignID != campaign.ID || !reflect.DeepEqual(got.Messages, all) || !got.CreatedAt.Equal(started.CreatedAt) {
			t.Errorf("%s() = %+v", name, got)
		}
	}
	if other, err := store.Get(t.Context(), newChatID("b")); err != nil || other.Messages[0].Text != "other" {
		t.Errorf("the other chat is %+v, %v", other, err)
	}
}

func TestCampaignShowsTheChatThatWasUsedLast(t *testing.T) {
	db := testdb.New(t)
	store := NewChatStore(db)
	campaign := create(t, NewCampaignStore(db))
	for _, letter := range []string{"a", "b", "a"} {
		saveChat(t, store, chat.Chat{ID: newChatID(letter), CampaignID: &campaign.ID, Messages: []chat.Message{firstMessage}})
	}
	if got, err := store.OfCampaign(t.Context(), campaign.ID); err != nil || got.ID != newChatID("a") {
		t.Errorf("OfCampaign() = %+v, %v", got, err)
	}
}

func TestUnfinishedChatsHaveNoCampaign(t *testing.T) {
	db := testdb.New(t)
	store := NewChatStore(db)
	campaign := create(t, NewCampaignStore(db))
	for _, letter := range []string{"c", "a", "b"} {
		saveChat(t, store, chat.Chat{ID: newChatID(letter), Messages: []chat.Message{firstMessage}})
	}
	saveChat(t, store, chat.Chat{ID: newChatID("d"), CampaignID: &campaign.ID, Messages: []chat.Message{firstMessage}})

	chats, err := store.Unfinished(t.Context(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(chats) != 2 || chats[0].ID != newChatID("b") || chats[1].ID != newChatID("a") {
		t.Errorf("Unfinished() = %+v, want b and a", chats)
	}
}

func TestChatErrors(t *testing.T) {
	store := NewChatStore(testdb.New(t))
	unknown := int64(99)
	if err := store.Save(t.Context(), chat.Chat{ID: newChatID("a"), CampaignID: &unknown, Messages: []chat.Message{firstMessage}}); !errors.Is(err, chat.ErrUnknownCampaign) {
		t.Errorf("Save() with an unknown campaign = %v", err)
	}
	if _, err := store.Get(t.Context(), newChatID("a")); !errors.Is(err, chat.ErrNotFound) {
		t.Errorf("Get() = %v", err)
	}
	if _, err := store.OfCampaign(t.Context(), unknown); !errors.Is(err, chat.ErrNotFound) {
		t.Errorf("OfCampaign() = %v", err)
	}
}
