package daily

import (
	"context"
	"fmt"
	"time"

	pkgprogress "github.com/SoWieMarkus/schmubble/pkg/progress"
)

// payoutBatch is how many days PayOut looks up at once.
const payoutBatch = 200

// PayOut pays the XP of every day that is over to everyone who played it.
// It returns the number of days paid. A day pays once, by the language with
// the best share of its solution (see pkgprogress.DailyXP).
func (s *Service) PayOut(ctx context.Context) (int, error) {
	total := 0
	for {
		days, err := s.repo.UnpaidDays(ctx, s.today(), payoutBatch)
		if err != nil {
			return total, err
		}
		for _, d := range days {
			paid, err := s.payDay(ctx, d.UserID, d.Day)
			if err != nil {
				return total, err
			}
			if paid {
				total++
			}
		}
		if len(days) < payoutBatch {
			return total, nil
		}
	}
}

// PayOutUser is PayOut for a single user, before their overview is shown.
func (s *Service) PayOutUser(ctx context.Context, userID int64) error {
	days, err := s.repo.UnpaidDaysOf(ctx, userID, s.today())
	if err != nil {
		return err
	}
	for _, d := range days {
		if _, err := s.payDay(ctx, userID, d); err != nil {
			return err
		}
	}
	return nil
}

// payDay pays the best language of userID on day. A day without a
// challenge file records nothing paid, so it is not looked at again.
func (s *Service) payDay(ctx context.Context, userID int64, day time.Time) (bool, error) {
	scores, err := s.repo.OfDays(ctx, userID, []time.Time{day})
	if err != nil {
		return false, err
	}
	best := Payout{Day: day}
	for _, sc := range scores {
		ch, err := s.source.Get(sc.Language, day)
		if err != nil {
			continue
		}
		if xp := pkgprogress.DailyXP(sc.Score, ch.Solution.Score); xp > best.XP || best.Language == "" {
			best.Language, best.XP = sc.Language, xp
		}
	}
	paid, err := s.repo.Pay(ctx, userID, best, s.now().UTC())
	if err != nil {
		return false, fmt.Errorf("pay daily xp: %w", err)
	}
	return paid, nil
}
