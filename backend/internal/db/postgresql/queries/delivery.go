package queries

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/KadirAygumus/case-study-insider/backend/internal/db/postgresql/models"
	"github.com/KadirAygumus/case-study-insider/backend/internal/modules/delivery"
)

// maxProblems keeps the list short if a provider writes something different in every
// reason.
const maxProblems = 20

// DeliveryStore is the message queue. It only uses PostgreSQL's clock, so workers
// on machines with different clocks still agree on what is due.
type DeliveryStore struct {
	db *gorm.DB
}

var (
	_ delivery.Store         = (*DeliveryStore)(nil)
	_ delivery.OverviewStore = (*DeliveryStore)(nil)
)

func NewDeliveryStore(db *gorm.DB) *DeliveryStore {
	return &DeliveryStore{db: db}
}

// Enqueue adds the messages of a campaign. A message that is already there stays
// as it is, so calling this twice doesn't send anything twice.
func (s *DeliveryStore) Enqueue(ctx context.Context, campaignID int64, messages []delivery.NewMessage) error {
	if len(messages) == 0 {
		return nil
	}

	rows := make([]models.Message, len(messages))
	for i, m := range messages {
		status := delivery.Queued
		if m.SkipReason != "" {
			status = delivery.Skipped
		}
		rows[i] = models.Message{
			CampaignID: campaignID,
			UserID:     m.UserID,
			Channel:    string(m.Channel),
			Subject:    m.Subject,
			Body:       m.Body,
			Status:     string(status),
			Reason:     m.SkipReason,
		}
	}
	err := s.db.WithContext(ctx).
		Clauses(clause.OnConflict{OnConstraint: "messages_once_per_person", DoNothing: true}).
		// The table fills these in.
		Omit("NextAttemptAt", "CreatedAt").
		CreateInBatches(rows, rowsPerInsert).Error
	if err != nil {
		return fmt.Errorf("queue messages: %w", err)
	}
	return nil
}

// Claim takes the next messages that are due and reserves their sending times. No
// other worker gets them until the lease ends. If this worker crashes, another one
// can take them after that.
func (s *DeliveryStore) Claim(ctx context.Context, r delivery.ClaimRequest) ([]delivery.Message, error) {
	claim := rand.Text()
	var rows []models.Message
	var first time.Time // when the first message may be sent, on this worker's clock
	var probe bool

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock the channel, so that no two workers get the same sending times.
		var channel models.Channel
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&channel, "name = ?", r.Channel).Error; err != nil {
			return err
		}
		// Read after the lock, because waiting for it takes time. now() would be the
		// start of the transaction.
		var now time.Time
		if err := tx.Raw("SELECT clock_timestamp()").Scan(&now).Error; err != nil {
			return err
		}
		here := time.Now()

		// 2. See whether the channel may send, and from when.
		if now.Before(channel.PausedUntil) {
			return nil
		}
		limit := r.Limit
		if channel.NextProbeAt != nil {
			if now.Before(*channel.NextProbeAt) {
				return nil
			}
			probe, limit = true, 1
		}
		start := channel.NextSendAt
		if start.Before(now) {
			start = now
		}
		if start.Sub(now) > r.MaxAhead {
			return nil
		}
		first = here.Add(start.Sub(now))

		// 3. Find the next messages, oldest first, so that one that is tried again
		// doesn't go behind newer campaigns. SKIP LOCKED passes over those whose result
		// is being saved right now. A message that is still "sending" when it is due
		// belongs to a worker that crashed or is too slow.
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("channel = ?", r.Channel).
			Where("status IN ?", []delivery.Status{delivery.Queued, delivery.Sending}).
			Where("next_attempt_at <= now()").
			Order("created_at, id").
			Limit(limit).
			Find(&rows).Error
		if err != nil || len(rows) == 0 {
			return err
		}

		// 4. Mark them as taken by this worker.
		ids := make([]int64, len(rows))
		for i, row := range rows {
			ids[i] = row.ID
		}
		err = tx.Model(&models.Message{}).Where("id IN ?", ids).Updates(map[string]any{
			"status":          delivery.Sending,
			"claim":           claim,
			"attempts":        gorm.Expr("attempts + 1"),
			"next_attempt_at": fromNow(r.Lease),
			// The worker that had it may have sent it before it crashed.
			"unclear_attempt": gorm.Expr("unclear_attempt OR status = ?", delivery.Sending),
		}).Error
		if err != nil {
			return err
		}

		// 5. Reserve their sending times.
		changes := map[string]any{"next_send_at": start.Add(time.Duration(len(rows)) * r.Gap)}
		if probe {
			// Nobody else tries until then, even if this worker crashes.
			changes["next_probe_at"] = now.Add(r.ProbeEvery)
		}
		return tx.Model(&channel).Updates(changes).Error
	})
	if err != nil {
		return nil, fmt.Errorf("take messages: %w", err)
	}

	messages := make([]delivery.Message, len(rows))
	for i, row := range rows {
		messages[i] = delivery.Message{
			ID:       row.ID,
			UserID:   row.UserID,
			Channel:  delivery.Channel(row.Channel),
			Subject:  row.Subject,
			Body:     row.Body,
			Attempt:  row.Attempts + 1,
			Claim:    claim,
			QueuedAt: row.CreatedAt,
			SendAt:   first.Add(time.Duration(i) * r.Gap),
			Probe:    probe,
		}
	}
	return messages, nil
}

// Finish saves what happened to a message. It returns delivery.ErrClaimLost, and
// saves nothing, if the worker no longer has the message.
func (s *DeliveryStore) Finish(ctx context.Context, m delivery.Message, r delivery.Result) error {
	attempts := gorm.Expr("attempts")
	if r.Uncounted {
		attempts = gorm.Expr("attempts - 1")
	}
	update := s.db.WithContext(ctx).Model(&models.Message{}).
		Where("id = ? AND claim = ?", m.ID, m.Claim).
		Updates(map[string]any{
			"status":          r.Status,
			"reason":          r.Reason,
			"claim":           nil,
			"attempts":        attempts,
			"next_attempt_at": fromNow(r.RetryIn),
			"unclear_attempt": gorm.Expr("unclear_attempt OR ?", r.Unclear),
		})
	if update.Error != nil {
		return fmt.Errorf("save result of message %d: %w", m.ID, update.Error)
	}
	if update.RowsAffected == 0 {
		return fmt.Errorf("message %d: %w", m.ID, delivery.ErrClaimLost)
	}
	return nil
}

// fromNow is a moment on PostgreSQL's clock.
func fromNow(d time.Duration) clause.Expr {
	return gorm.Expr("now() + make_interval(secs => ?)", d.Seconds())
}

// Recipient only reads users, which belongs to another module.
func (s *DeliveryStore) Recipient(ctx context.Context, userID int64) (delivery.Recipient, error) {
	var user models.User
	if err := s.db.WithContext(ctx).Take(&user, userID).Error; err != nil {
		return delivery.Recipient{}, fmt.Errorf("find recipient: %w", err)
	}
	return delivery.Recipient{
		Phone:      user.Phone,
		Email:      user.Email,
		SMSOptIn:   user.SMSOptIn,
		EmailOptIn: user.EmailOptIn,
	}, nil
}

// Paused is asked right before sending, so that a pause also reaches messages that
// were already taken.
func (s *DeliveryStore) Paused(ctx context.Context, m delivery.Message) (bool, error) {
	var paused int64
	err := s.db.WithContext(ctx).Model(&models.Channel{}).
		Where("name = ?", m.Channel).
		Where("paused_until > now() OR (next_probe_at IS NOT NULL AND NOT ?)", m.Probe).
		Count(&paused).Error
	if err != nil {
		return false, fmt.Errorf("read pause: %w", err)
	}
	return paused > 0, nil
}

func (s *DeliveryStore) PauseChannel(ctx context.Context, channel delivery.Channel, d time.Duration) error {
	return s.changeChannel(ctx, channel, "paused_until", gorm.Expr("GREATEST(paused_until, ?)", fromNow(d)))
}

func (s *DeliveryStore) StopChannel(ctx context.Context, channel delivery.Channel, probeIn time.Duration) error {
	return s.changeChannel(ctx, channel, "next_probe_at", fromNow(probeIn))
}

// RestartChannel doesn't end a pause after a 429.
func (s *DeliveryStore) RestartChannel(ctx context.Context, channel delivery.Channel) error {
	return s.changeChannel(ctx, channel, "next_probe_at", nil)
}

func (s *DeliveryStore) changeChannel(ctx context.Context, channel delivery.Channel, column string, value any) error {
	err := s.db.WithContext(ctx).Model(&models.Channel{}).Where("name = ?", channel).Update(column, value).Error
	if err != nil {
		return fmt.Errorf("change channel %s: %w", channel, err)
	}
	return nil
}

// Overview only reads, so it never waits for the workers.
func (s *DeliveryStore) Overview(ctx context.Context) ([]delivery.ChannelOverview, error) {
	progress, err := s.countMessages(ctx, s.db.Model(&models.Message{}))
	if err != nil {
		return nil, err
	}
	overview := make([]delivery.ChannelOverview, len(progress))
	for i, p := range progress {
		overview[i] = p.ChannelOverview
	}
	return overview, nil
}

// Progress only reads, too. It can be asked for every second.
func (s *DeliveryStore) Progress(ctx context.Context, campaignID int64) ([]delivery.ChannelProgress, error) {
	progress, err := s.countMessages(ctx, s.db.Model(&models.Message{}).Where("campaign_id = ?", campaignID))
	if err != nil {
		return nil, err
	}
	var problems []struct {
		Channel delivery.Channel
		delivery.Problem
	}
	err = s.db.WithContext(ctx).Model(&models.Message{}).
		Select("channel, status, reason, count(*) AS messages").
		Where("campaign_id = ? AND status IN ?", campaignID, []delivery.Status{delivery.Failed, delivery.Skipped}).
		Group("channel, status, reason").
		Order("messages DESC, reason").
		Limit(maxProblems).
		Scan(&problems).Error
	if err != nil {
		return nil, fmt.Errorf("read problems of campaign %d: %w", campaignID, err)
	}
	for i := range progress {
		for _, p := range problems {
			if p.Channel == progress[i].Channel {
				progress[i].Problems = append(progress[i].Problems, p.Problem)
			}
		}
	}
	return progress, nil
}

// countMessages returns every channel with its state, and counts the given messages.
func (s *DeliveryStore) countMessages(ctx context.Context, messages *gorm.DB) ([]delivery.ChannelProgress, error) {
	var channels []struct {
		Name    delivery.Channel
		Paused  bool
		Stopped bool
	}
	err := s.db.WithContext(ctx).Model(&models.Channel{}).
		Select("name, paused_until > now() AS paused, next_probe_at IS NOT NULL AS stopped").
		Order("name DESC"). // SMS first
		Scan(&channels).Error
	if err != nil {
		return nil, fmt.Errorf("read channels: %w", err)
	}
	var counts []struct {
		Channel  delivery.Channel
		Status   delivery.Status
		Messages int
		Unclear  int
	}
	err = messages.WithContext(ctx).
		Select("channel, status, count(*) AS messages, count(*) FILTER (WHERE unclear_attempt) AS unclear").
		Group("channel, status").
		Scan(&counts).Error
	if err != nil {
		return nil, fmt.Errorf("count messages: %w", err)
	}

	progress := make([]delivery.ChannelProgress, len(channels))
	for i, c := range channels {
		progress[i].ChannelOverview = delivery.ChannelOverview{
			Channel: c.Name, Paused: c.Paused, Stopped: c.Stopped, Messages: map[delivery.Status]int{},
		}
		for _, count := range counts {
			if count.Channel != c.Name {
				continue
			}
			progress[i].Messages[count.Status] = count.Messages
			if count.Status == delivery.Failed || count.Status == delivery.Skipped {
				progress[i].MayHaveArrived += count.Unclear
			}
		}
	}
	return progress, nil
}
