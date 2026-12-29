package queries

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/models"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/delivery"
)

const campaignID = 1

func TestQueuedMessageIsSavedCompletely(t *testing.T) {
	db := testdb.New(t)
	users := addUsers(t, db, 1)
	enqueue(t, db, []delivery.NewMessage{
		{UserID: users[0], Channel: delivery.SMS, Body: "Merhaba Ayşe"},
		{UserID: users[0], Channel: delivery.Email, Subject: "Konu", Body: "Selam", SkipReason: "too long"},
	})

	sms, email := savedMessage(t, db, delivery.SMS), savedMessage(t, db, delivery.Email)
	if sms.CampaignID != campaignID || sms.UserID != users[0] || sms.Body != "Merhaba Ayşe" || sms.Status != "queued" {
		t.Errorf("saved SMS = %+v", sms)
	}
	if email.Subject != "Konu" || email.Body != "Selam" || email.Status != "skipped" || email.Reason != "too long" {
		t.Errorf("saved email = %+v", email)
	}
	if got := claim(t, db, delivery.Email, 10); len(got) != 0 {
		t.Errorf("claimed %+v, want nothing, because the email is skipped", got)
	}
}

// An approval can arrive twice, even while the messages are being sent.
func TestQueueingTwiceChangesNothing(t *testing.T) {
	db := testdb.New(t)
	messages := smsTo(addUsers(t, db, 3))
	enqueue(t, db, messages)
	sent := claimOne(t, db)
	finish(t, db, sent, delivery.Result{Status: delivery.Sent})

	enqueue(t, db, messages)

	if got := countRows(t, db, "messages"); got != 3 {
		t.Errorf("%d messages, want 3", got)
	}
	if got := claim(t, db, delivery.SMS, 10); len(got) != 2 {
		t.Errorf("claimed %d messages, want the 2 that weren't sent", len(got))
	}

	// Another campaign may write to the same people.
	if err := NewDeliveryStore(db).Enqueue(t.Context(), campaignID+1, messages); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	if got := countRows(t, db, "messages"); got != 6 {
		t.Errorf("%d messages after another campaign, want 6", got)
	}
}

// Later, approving a campaign and queueing its messages will share a transaction.
func TestQueueingIsUndoneWithItsTransaction(t *testing.T) {
	db := testdb.New(t)
	messages := smsTo(addUsers(t, db, 2))

	tx := db.Begin()
	enqueue(t, tx, messages)
	if err := tx.Rollback().Error; err != nil {
		t.Fatal(err)
	}

	if got := countRows(t, db, "messages"); got != 0 {
		t.Errorf("%d messages left behind, want 0", got)
	}
}

func TestClaimTakesOnlyItsChannelAndLimit(t *testing.T) {
	db := testdb.New(t)
	users := addUsers(t, db, 3)
	messages := smsTo(users)
	messages = append(messages, delivery.NewMessage{UserID: users[0], Channel: delivery.Email, Subject: "Konu", Body: "Selam"})
	enqueue(t, db, messages)

	got := claim(t, db, delivery.SMS, 2)
	if len(got) != 2 {
		t.Fatalf("claimed %d messages, want 2", len(got))
	}
	for _, m := range got {
		if m.Channel != delivery.SMS || m.Body != "Merhaba" || m.UserID == 0 || m.Attempt != 1 || m.Claim == "" {
			t.Errorf("claimed %+v", m)
		}
	}
	email := claim(t, db, delivery.Email, 10)
	if len(email) != 1 || email[0].Subject != "Konu" {
		t.Errorf("claimed emails = %+v, want the one with its subject", email)
	}
}

func TestWorkersNeverTakeTheSameMessage(t *testing.T) {
	db := testdb.New(t)
	const total = 200
	enqueue(t, db, smsTo(addUsers(t, db, total)))

	var mu sync.Mutex
	taken := map[int64]int{}
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			for {
				got, err := NewDeliveryStore(db).Claim(t.Context(), delivery.SMS, 10, time.Minute)
				if err != nil {
					t.Errorf("Claim() error = %v", err)
					return
				}
				if len(got) == 0 {
					return
				}
				mu.Lock()
				for _, m := range got {
					taken[m.ID]++
				}
				mu.Unlock()
			}
		})
	}
	workers.Wait()

	if len(taken) != total {
		t.Errorf("%d messages were taken, want %d", len(taken), total)
	}
	for id, times := range taken {
		if times != 1 {
			t.Errorf("message %d was taken %d times", id, times)
		}
	}
}

func TestClaimDoesNotWaitForAnotherWorker(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 2)))
	// This worker has taken a message, but its transaction is still open.
	other := db.Begin()
	defer other.Rollback()
	first := claim(t, other, delivery.SMS, 1)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	second, err := NewDeliveryStore(db).Claim(ctx, delivery.SMS, 1, time.Minute)
	if err != nil {
		t.Fatalf("Claim() error = %v, want the next message right away", err)
	}
	if len(first) != 1 || len(second) != 1 || first[0].ID == second[0].ID {
		t.Errorf("claimed %+v and %+v, want two different messages", first, second)
	}
}

func TestMessageOfACrashedWorkerIsTakenOver(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 1)))
	crashed := claimOne(t, db)

	if got := claim(t, db, delivery.SMS, 1); len(got) != 0 {
		t.Fatalf("claimed %+v, but the first worker still has time", got)
	}
	timePasses(t, db, 59*time.Second)
	if got := claim(t, db, delivery.SMS, 1); len(got) != 0 {
		t.Fatalf("claimed %+v after 59 seconds, want nothing before a minute", got)
	}
	timePasses(t, db, 2*time.Second)

	got := claim(t, db, delivery.SMS, 1)
	if len(got) != 1 {
		t.Fatal("nobody could take over the message")
	}
	if got[0].ID != crashed.ID || got[0].Attempt != 2 || got[0].Claim == crashed.Claim {
		t.Errorf("claimed %+v after %+v, want the same message, attempt 2 and a new claim", got[0], crashed)
	}
}

func TestReplacedWorkerCannotSaveItsResult(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 1)))
	slow := claimOne(t, db)
	timePasses(t, db, 2*time.Minute)
	current := claimOne(t, db)

	err := NewDeliveryStore(db).Finish(t.Context(), slow, delivery.Result{Status: delivery.Failed, Reason: "timeout"})
	if !errors.Is(err, delivery.ErrClaimLost) {
		t.Errorf("Finish() by the slow worker: error = %v, want %v", err, delivery.ErrClaimLost)
	}
	finish(t, db, current, delivery.Result{Status: delivery.Sent})
	if got := savedMessage(t, db, delivery.SMS); got.Status != "sent" {
		t.Errorf("status = %q, want sent", got.Status)
	}
}

func TestFinishedMessageIsNeverTakenAgain(t *testing.T) {
	for _, result := range []delivery.Result{
		{Status: delivery.Sent},
		{Status: delivery.Failed, Reason: "invalid number"},
		{Status: delivery.Skipped, Reason: "consent withdrawn"},
	} {
		t.Run(string(result.Status), func(t *testing.T) {
			db := testdb.New(t)
			enqueue(t, db, smsTo(addUsers(t, db, 1)))
			finish(t, db, claimOne(t, db), result)

			got := savedMessage(t, db, delivery.SMS)
			if got.Status != string(result.Status) || got.Reason != result.Reason || got.Attempts != 1 {
				t.Errorf("saved %+v, want %+v after 1 attempt", got, result)
			}
			timePasses(t, db, 48*time.Hour)
			if again := claim(t, db, delivery.SMS, 1); len(again) != 0 {
				t.Errorf("claimed %+v again", again)
			}
		})
	}
}

func TestRetryWaits(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 1)))
	first := claimOne(t, db)
	finish(t, db, first, delivery.Result{Status: delivery.Queued, Reason: "provider error", RetryIn: 10 * time.Second})

	if got := savedMessage(t, db, delivery.SMS); got.Status != "queued" || got.Reason != "provider error" {
		t.Errorf("saved %+v, want it queued with the reason", got)
	}
	timePasses(t, db, 8*time.Second)
	if got := claim(t, db, delivery.SMS, 1); len(got) != 0 {
		t.Fatalf("claimed %+v after 8 seconds, want nothing before 10", got)
	}
	timePasses(t, db, 3*time.Second)
	got := claim(t, db, delivery.SMS, 1)
	if len(got) != 1 || got[0].ID != first.ID || got[0].Attempt != 2 {
		t.Errorf("claimed %+v, want attempt 2 of message %d", got, first.ID)
	}
}

// A 429 says nothing about the message, so it keeps its six attempts.
func TestUncountedAttemptIsGivenBack(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 1)))
	finish(t, db, claimOne(t, db), delivery.Result{Status: delivery.Queued, Reason: "429", Uncounted: true})
	if got := claimOne(t, db); got.Attempt != 1 {
		t.Errorf("attempt = %d, want 1 again", got.Attempt)
	}
}

func TestClaimSaysWhenTheMessageWasQueued(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 1)))
	if err := db.Exec("UPDATE messages SET created_at = created_at - interval '3 hours'").Error; err != nil {
		t.Fatal(err)
	}
	if got := time.Since(claimOne(t, db).QueuedAt); got < 179*time.Minute || got > 181*time.Minute {
		t.Errorf("queued %v ago, want 3 hours", got)
	}
}

func TestRecipientIsReadAgainEachTime(t *testing.T) {
	db := testdb.New(t)
	id := addUsers(t, db, 2)[1]
	store := NewDeliveryStore(db)
	for _, want := range []delivery.Recipient{
		{Phone: "+999000000001", Email: "user1@example.com", SMSOptIn: true},
		{Phone: "+999000000077", Email: "new@example.com", EmailOptIn: true},
	} {
		err := db.Exec("UPDATE users SET phone = ?, email = ?, sms_opt_in = ?, email_opt_in = ? WHERE id = ?",
			want.Phone, want.Email, want.SMSOptIn, want.EmailOptIn, id).Error
		if err != nil {
			t.Fatal(err)
		}
		if got, err := store.Recipient(t.Context(), id); err != nil || got != want {
			t.Errorf("Recipient() = %+v, %v, want %+v", got, err, want)
		}
	}
	// Without an error, someone who is missing would look like someone without consent.
	if got, err := store.Recipient(t.Context(), id+1); err == nil {
		t.Errorf("Recipient() of nobody = %+v, want an error", got)
	}
}

func addUsers(t *testing.T, db *gorm.DB, n int) []int64 {
	t.Helper()
	ids := make([]int64, n)
	for i := range ids {
		id, err := testdb.AddUser(db, fmt.Sprintf("user%d@example.com", i), fmt.Sprintf("+999%09d", i))
		if err != nil {
			t.Fatalf("add user: %v", err)
		}
		ids[i] = id
	}
	return ids
}

func smsTo(users []int64) []delivery.NewMessage {
	messages := make([]delivery.NewMessage, len(users))
	for i, id := range users {
		messages[i] = delivery.NewMessage{UserID: id, Channel: delivery.SMS, Body: "Merhaba"}
	}
	return messages
}

func enqueue(t *testing.T, db *gorm.DB, messages []delivery.NewMessage) {
	t.Helper()
	if err := NewDeliveryStore(db).Enqueue(t.Context(), campaignID, messages); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
}

// claim lets the worker keep the messages for a minute.
func claim(t *testing.T, db *gorm.DB, channel delivery.Channel, limit int) []delivery.Message {
	t.Helper()
	messages, err := NewDeliveryStore(db).Claim(t.Context(), channel, limit, time.Minute)
	if err != nil {
		t.Fatalf("Claim() error = %v", err)
	}
	return messages
}

func claimOne(t *testing.T, db *gorm.DB) delivery.Message {
	t.Helper()
	messages := claim(t, db, delivery.SMS, 1)
	if len(messages) != 1 {
		t.Fatalf("claimed %d messages, want 1", len(messages))
	}
	return messages[0]
}

func finish(t *testing.T, db *gorm.DB, m delivery.Message, r delivery.Result) {
	t.Helper()
	if err := NewDeliveryStore(db).Finish(t.Context(), m, r); err != nil {
		t.Fatalf("Finish() error = %v", err)
	}
}

// timePasses moves every message back in time instead of waiting.
func timePasses(t *testing.T, db *gorm.DB, d time.Duration) {
	t.Helper()
	err := db.Exec("UPDATE messages SET next_attempt_at = next_attempt_at - make_interval(secs => ?)", d.Seconds()).Error
	if err != nil {
		t.Fatal(err)
	}
}

// savedMessage expects one message on this channel.
func savedMessage(t *testing.T, db *gorm.DB, channel delivery.Channel) models.Message {
	t.Helper()
	var rows []models.Message
	if err := db.Where("channel = ?", channel).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("%d saved messages on %s, want 1", len(rows), channel)
	}
	return rows[0]
}
