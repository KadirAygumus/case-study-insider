package queries

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/models"
	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/testdb"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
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
	if err := testdb.AddCampaign(db, campaignID+1); err != nil {
		t.Fatal(err)
	}
	if err := NewDeliveryStore(db).Enqueue(t.Context(), campaignID+1, messages); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	if got := countRows(t, db, "messages"); got != 6 {
		t.Errorf("%d messages after another campaign, want 6", got)
	}
}

// Approving a campaign and queueing its messages share a transaction.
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

// Otherwise a pause or an error would put a campaign behind all newer ones.
func TestMessageThatIsTriedAgainGoesBeforeNewerCampaigns(t *testing.T) {
	db := testdb.New(t)
	users := addUsers(t, db, 2)
	enqueue(t, db, smsTo(users))
	first := claimOne(t, db)
	if err := testdb.AddCampaign(db, campaignID+1); err != nil {
		t.Fatal(err)
	}
	if err := NewDeliveryStore(db).Enqueue(t.Context(), campaignID+1, smsTo(users)); err != nil {
		t.Fatal(err)
	}
	finish(t, db, first, delivery.Result{Status: delivery.Queued, Reason: "status 500"})

	again := claimOne(t, db)
	if again.ID != first.ID {
		t.Fatalf("claimed message %d, want %d, which is older", again.ID, first.ID)
	}
	// While it waits for its next attempt, the others don't wait for it.
	finish(t, db, again, delivery.Result{Status: delivery.Queued, Reason: "status 500", RetryIn: time.Hour})
	if next := claimOne(t, db); next.ID == first.ID || next.UserID != users[1] {
		t.Errorf("claimed %+v, want the second message of the first campaign", next)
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
				got, err := NewDeliveryStore(db).Claim(t.Context(), request(delivery.SMS, 10))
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

func TestClaimPassesOverALockedMessage(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 2)))
	// Such as a worker that is saving a late result right now.
	other := db.Begin()
	defer other.Rollback()
	var locked int64
	if err := other.Raw("SELECT id FROM messages ORDER BY id LIMIT 1 FOR UPDATE").Scan(&locked).Error; err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	got, err := NewDeliveryStore(db).Claim(ctx, request(delivery.SMS, 1))
	if err != nil {
		t.Fatalf("Claim() error = %v, want the next message right away", err)
	}
	if len(got) != 1 || got[0].ID == locked {
		t.Errorf("claimed %+v, want the message that isn't locked (%d is)", got, locked)
	}
}

// The gap is a whole second here, so that a slow test computer changes nothing.
func TestWorkersShareTheSendingTimes(t *testing.T) {
	db := testdb.New(t)
	const total = 40
	enqueue(t, db, smsTo(addUsers(t, db, total)))
	began := time.Now()

	var mu sync.Mutex
	var times []time.Time
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			r := request(delivery.SMS, 5)
			r.Gap, r.MaxAhead = time.Second, time.Hour
			got, err := NewDeliveryStore(db).Claim(t.Context(), r)
			if err != nil {
				t.Errorf("Claim() error = %v", err)
			}
			mu.Lock()
			defer mu.Unlock()
			for _, m := range got {
				times = append(times, m.SendAt)
			}
		})
	}
	workers.Wait()

	if len(times) != total {
		t.Fatalf("%d sending times, want %d", len(times), total)
	}
	slices.SortFunc(times, time.Time.Compare)
	for i, at := range times {
		if off := at.Sub(began) - time.Duration(i)*time.Second; off < -100*time.Millisecond || off > 900*time.Millisecond {
			t.Errorf("message %d is sent after %v, want about %ds", i, at.Sub(began), i)
		}
	}
}

func TestQuietTimeIsNotSavedUp(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 3)))
	timePassesForChannels(t, db, time.Hour)

	r := request(delivery.SMS, 3)
	r.Gap = time.Second
	got, err := NewDeliveryStore(db).Claim(t.Context(), r)
	if err != nil || len(got) != 3 {
		t.Fatalf("Claim() = %+v, %v, want 3 messages", got, err)
	}
	for i, m := range got {
		if off := time.Until(m.SendAt) - time.Duration(i)*time.Second; off < -900*time.Millisecond || off > 100*time.Millisecond {
			t.Errorf("message %d is sent in %v, want about %ds", i, time.Until(m.SendAt), i)
		}
	}
}

func TestNothingIsTakenTooFarAhead(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 20)))
	r := request(delivery.SMS, 10)
	r.Gap = time.Second
	store := NewDeliveryStore(db)
	if got, err := store.Claim(t.Context(), r); err != nil || len(got) != 10 {
		t.Fatalf("Claim() = %d messages, %v, want 10", len(got), err)
	}
	if got, err := store.Claim(t.Context(), r); err != nil || len(got) != 0 {
		t.Errorf("Claim() = %d messages, %v, want none, because the next time is in 10 seconds", len(got), err)
	}
	timePassesForChannels(t, db, 9500*time.Millisecond)
	if got, err := store.Claim(t.Context(), r); err != nil || len(got) != 10 {
		t.Errorf("Claim() = %d messages, %v, want 10 again", len(got), err)
	}
}

func TestEmptyQueueUsesNoSendingTimes(t *testing.T) {
	db := testdb.New(t)
	r := request(delivery.SMS, 10)
	r.Gap = time.Minute
	store := NewDeliveryStore(db)
	if _, err := store.Claim(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	enqueue(t, db, smsTo(addUsers(t, db, 1)))
	if got, err := store.Claim(t.Context(), r); err != nil || len(got) != 1 {
		t.Errorf("Claim() = %+v, %v, want the message right away", got, err)
	}
}

func TestPauseHoldsOneChannel(t *testing.T) {
	db := testdb.New(t)
	users := addUsers(t, db, 3)
	enqueue(t, db, append(smsTo(users),
		delivery.NewMessage{UserID: users[0], Channel: delivery.Email, Subject: "Konu", Body: "Selam"}))
	store := NewDeliveryStore(db)
	waiting := claimOne(t, db)
	if paused(t, store, waiting) {
		t.Error("paused before the pause")
	}

	for _, d := range []time.Duration{30 * time.Second, time.Second} { // the shorter one changes nothing
		if err := store.PauseChannel(t.Context(), delivery.SMS, d); err != nil {
			t.Fatalf("PauseChannel() error = %v", err)
		}
	}

	timePassesForChannels(t, db, 28*time.Second)
	if got := claim(t, db, delivery.SMS, 1); len(got) != 0 {
		t.Errorf("claimed %+v after 28 of 30 seconds", got)
	}
	if !paused(t, store, waiting) {
		t.Error("a message that was already taken isn't paused")
	}
	probe := waiting
	probe.Probe = true
	if !paused(t, store, probe) {
		t.Error("a probe ignores the pause")
	}
	email := claim(t, db, delivery.Email, 1)
	if len(email) != 1 || paused(t, store, email[0]) {
		t.Errorf("claimed emails = %+v, want one that isn't paused", email)
	}

	timePassesForChannels(t, db, 3*time.Second)
	if paused(t, store, waiting) {
		t.Error("still paused after 31 seconds")
	}
	if got := claim(t, db, delivery.SMS, 2); len(got) != 2 {
		t.Errorf("claimed %d messages after the pause, want 2", len(got))
	}
}

func TestStoppedChannelTriesOneMessage(t *testing.T) {
	db := testdb.New(t)
	users := addUsers(t, db, 10)
	enqueue(t, db, append(smsTo(users),
		delivery.NewMessage{UserID: users[0], Channel: delivery.Email, Subject: "Konu", Body: "Selam"}))
	store := NewDeliveryStore(db)
	waiting := claimOne(t, db)
	if waiting.Probe {
		t.Error("a probe on a channel that works")
	}
	if err := store.StopChannel(t.Context(), delivery.SMS, 10*time.Second); err != nil {
		t.Fatalf("StopChannel() error = %v", err)
	}

	if got := claim(t, db, delivery.SMS, 5); len(got) != 0 {
		t.Errorf("claimed %+v right after stopping", got)
	}
	if !paused(t, store, waiting) {
		t.Error("a message that was already taken isn't held back")
	}
	if got := claim(t, db, delivery.Email, 5); len(got) != 1 || got[0].Probe {
		t.Errorf("claimed emails = %+v, want a normal one", got)
	}

	for range 2 { // the first probe fails, or its worker crashes
		timePassesForChannels(t, db, 11*time.Second)
		probe := claim(t, db, delivery.SMS, 5)
		if len(probe) != 1 || !probe[0].Probe || paused(t, store, probe[0]) {
			t.Fatalf("claimed %+v after 11 seconds, want one probe that may be sent", probe)
		}
		if got := claim(t, db, delivery.SMS, 5); len(got) != 0 {
			t.Errorf("claimed %+v while another worker is trying", got)
		}
	}
	if !paused(t, store, waiting) {
		t.Error("other messages may be sent during a probe")
	}

	if err := store.RestartChannel(t.Context(), delivery.SMS); err != nil {
		t.Fatalf("RestartChannel() error = %v", err)
	}
	if got := claim(t, db, delivery.SMS, 5); len(got) != 5 || got[0].Probe {
		t.Errorf("claimed %+v after the restart, want 5 normal messages", got)
	}
	if paused(t, store, waiting) {
		t.Error("still held back after the restart")
	}
}

// A 429 from another message may arrive during a probe.
func TestRestartKeepsThePause(t *testing.T) {
	db := testdb.New(t)
	enqueue(t, db, smsTo(addUsers(t, db, 1)))
	store := NewDeliveryStore(db)
	for _, err := range []error{
		store.StopChannel(t.Context(), delivery.SMS, 0),
		store.PauseChannel(t.Context(), delivery.SMS, time.Minute),
		store.RestartChannel(t.Context(), delivery.SMS),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := claim(t, db, delivery.SMS, 1); len(got) != 0 {
		t.Errorf("claimed %+v during the pause", got)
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

func TestOverview(t *testing.T) {
	db := testdb.New(t)
	store := NewDeliveryStore(db)
	enqueue(t, db, smsTo(addUsers(t, db, 5)))
	finish(t, db, claimOne(t, db), delivery.Result{Status: delivery.Sent})
	finish(t, db, claimOne(t, db), delivery.Result{Status: delivery.Failed, Reason: "invalid number"})
	claimOne(t, db)
	if err := store.PauseChannel(t.Context(), delivery.SMS, time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := store.StopChannel(t.Context(), delivery.Email, 0); err != nil {
		t.Fatal(err)
	}

	got, err := store.Overview(t.Context())
	if err != nil {
		t.Fatalf("Overview() error = %v", err)
	}
	want := []delivery.ChannelOverview{
		{Channel: delivery.SMS, Paused: true, Messages: map[delivery.Status]int{
			delivery.Queued: 2, delivery.Sending: 1, delivery.Sent: 1, delivery.Failed: 1,
		}},
		{Channel: delivery.Email, Stopped: true, Messages: map[delivery.Status]int{}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Overview() = %+v, want %+v", got, want)
	}
}

func TestProgressCountsOneCampaign(t *testing.T) {
	db := testdb.New(t)
	users := addUsers(t, db, 6)
	messages := append(smsTo(users), delivery.NewMessage{UserID: users[0], Channel: delivery.Email, Subject: "Konu", Body: "Selam", SkipReason: "too long"})
	enqueue(t, db, messages)
	for _, r := range []delivery.Result{
		{Status: delivery.Sent, Unclear: true}, // it arrived for sure, so it isn't counted
		{Status: delivery.Failed, Reason: "bad number"},
		{Status: delivery.Failed, Reason: "bad number"},
		{Status: delivery.Failed, Reason: "gave up", Unclear: true},
	} {
		finish(t, db, claimOne(t, db), r)
	}
	claimOne(t, db)
	if err := testdb.AddCampaign(db, campaignID+1); err != nil {
		t.Fatal(err)
	}
	if err := NewDeliveryStore(db).Enqueue(t.Context(), campaignID+1, messages); err != nil {
		t.Fatal(err)
	}
	if err := NewDeliveryStore(db).PauseChannel(t.Context(), delivery.SMS, time.Minute); err != nil {
		t.Fatal(err)
	}

	got, err := NewDeliveryStore(db).Progress(t.Context(), campaignID)
	if err != nil {
		t.Fatalf("Progress() error = %v", err)
	}
	want := []delivery.ChannelProgress{
		{
			ChannelOverview: delivery.ChannelOverview{Channel: delivery.SMS, Paused: true, Messages: map[delivery.Status]int{
				delivery.Queued: 1, delivery.Sending: 1, delivery.Sent: 1, delivery.Failed: 3,
			}},
			MayHaveArrived: 1,
			Problems: []delivery.Problem{
				{Status: delivery.Failed, Reason: "bad number", Messages: 2}, {Status: delivery.Failed, Reason: "gave up", Messages: 1},
			},
		},
		{
			ChannelOverview: delivery.ChannelOverview{Channel: delivery.Email, Messages: map[delivery.Status]int{delivery.Skipped: 1}},
			Problems:        []delivery.Problem{{Status: delivery.Skipped, Reason: "too long", Messages: 1}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Progress() =\n%+v, want\n%+v", got, want)
	}
}

// An unclear attempt counts, even if a later one got a clear answer.
func TestUnclearAttemptIsRemembered(t *testing.T) {
	again := delivery.Result{Status: delivery.Queued, Reason: "no answer"}
	unclear := again
	unclear.Unclear = true
	rejected := delivery.Result{Status: delivery.Failed, Reason: "bad number"}
	withdrawn := delivery.Result{Status: delivery.Skipped, Reason: "consent was withdrawn"}

	for _, tt := range []struct {
		name    string
		results []delivery.Result
		crash   bool // the first worker never saves its result
		want    int
	}{
		{"rejected at once", []delivery.Result{rejected}, false, 0},
		{"clear answers only", []delivery.Result{again, rejected}, false, 0},
		{"unclear, then rejected", []delivery.Result{unclear, again, rejected}, false, 1},
		{"unclear, then skipped", []delivery.Result{unclear, withdrawn}, false, 1},
		{"a worker crashed, then rejected", []delivery.Result{rejected}, true, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			db := testdb.New(t)
			enqueue(t, db, smsTo(addUsers(t, db, 1)))
			if tt.crash {
				claimOne(t, db)
				timePasses(t, db, 2*time.Minute)
			}
			for _, r := range tt.results {
				finish(t, db, claimOne(t, db), r)
			}
			got, err := NewDeliveryStore(db).Progress(t.Context(), campaignID)
			if err != nil || len(got) != 2 {
				t.Fatalf("Progress() = %+v, %v, want two channels", got, err)
			}
			if got[0].MayHaveArrived != tt.want {
				t.Errorf("%d may have arrived, want %d", got[0].MayHaveArrived, tt.want)
			}
		})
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
	if err := testdb.AddCampaign(db, campaignID); err != nil {
		t.Fatal(err)
	}
	if err := NewDeliveryStore(db).Enqueue(t.Context(), campaignID, messages); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
}

// request lets the worker keep the messages for a minute, without a speed limit.
func request(channel delivery.Channel, limit int) delivery.ClaimRequest {
	return delivery.ClaimRequest{
		Channel: channel, Limit: limit, Lease: time.Minute, MaxAhead: time.Second, ProbeEvery: 10 * time.Second,
	}
}

func paused(t *testing.T, store *DeliveryStore, m delivery.Message) bool {
	t.Helper()
	got, err := store.Paused(t.Context(), m)
	if err != nil {
		t.Fatalf("Paused() error = %v", err)
	}
	return got
}

func claim(t *testing.T, db *gorm.DB, channel delivery.Channel, limit int) []delivery.Message {
	t.Helper()
	messages, err := NewDeliveryStore(db).Claim(t.Context(), request(channel, limit))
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

// timePassesForChannels moves the sending times and the pauses back.
func timePassesForChannels(t *testing.T, db *gorm.DB, d time.Duration) {
	t.Helper()
	err := db.Exec(`UPDATE channels SET next_send_at = next_send_at - make_interval(secs => @s),
		paused_until = paused_until - make_interval(secs => @s),
		next_probe_at = next_probe_at - make_interval(secs => @s)`, map[string]any{"s": d.Seconds()}).Error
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
