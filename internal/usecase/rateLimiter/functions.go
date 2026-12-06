package rateLimiter

import (
	"context"
	"time"

	entity "github.com/dreamervulpi/tourney-helper/internal/entity/rateLimiter"
)

const minRetryDelay = 50 * time.Millisecond

func (r *RateLimiter) Wait(ctx context.Context, operation entity.Operation) error {
	for {
		if err := r.Allow(operation); err == nil {
			return nil
		}

		delay := r.Delay(operation)
		if delay <= 0 {
			// Allow() failed but the delay was not computable (window boundary).
			// Do not bypass the limit: back off briefly and retry.
			delay = minRetryDelay
		}
		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (r *RateLimiter) Allow(operation entity.Operation) error {
	snapshot := r.reader.Snapshot()

	r.mu.Lock()
	defer r.mu.Unlock()

	r.resetReservations()

	limits := r.rules.Limits()

	switch operation.Type {

	case entity.OperationRequest:
		// Per second
		currentSecond := snapshot.Current.RequestAttemptsLastSecond + r.ReservedRequestsSecond
		if limits.RequestPerSecond > 0 && currentSecond+operation.Cost > limits.RequestPerSecond {
			return entity.ErrRequestLimit
		}

		// Per minute
		currentMinute := snapshot.Current.RequestAttemptsLastMinute + r.ReservedRequestsMinute
		if limits.RequestPerMinute > 0 && currentMinute+operation.Cost > limits.RequestPerMinute {
			return entity.ErrRequestLimit
		}

		r.ReservedRequestsSecond += operation.Cost
		r.ReservedRequestsMinute += operation.Cost
	case entity.OperationMessage:
		currentMinute := snapshot.Current.MessageAttemptsLastMinute + r.ReservedMessagesMinute
		if limits.MessagesPerMinute > 0 && currentMinute+operation.Cost > limits.MessagesPerMinute {
			return entity.ErrMessageLimit
		}
		r.ReservedMessagesMinute += operation.Cost
	default:
		return entity.ErrUnknownOperation
	}

	return nil
}

func (r *RateLimiter) Delay(operation entity.Operation) time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.resetReservations()

	limits := r.rules.Limits()
	snapshot := r.reader.Snapshot()

	switch operation.Type {
	case entity.OperationRequest:
		var delay time.Duration

		usedSecond := snapshot.Current.RequestAttemptsLastSecond + r.ReservedRequestsSecond
		violatedSecond := limits.RequestPerSecond > 0 && usedSecond+operation.Cost > limits.RequestPerSecond
		if violatedSecond {
			delay = snapshot.Current.RequestWindowRemaining
		}

		usedMinute := snapshot.Current.RequestAttemptsLastMinute + r.ReservedRequestsMinute
		violatedMinute := limits.RequestPerMinute > 0 && usedMinute+operation.Cost > limits.RequestPerMinute
		if violatedMinute {
			if snapshot.Current.RequestMinuteWindowRemaining > delay {
				delay = snapshot.Current.RequestMinuteWindowRemaining
			}
		}

		if delay <= 0 && (violatedSecond || violatedMinute) {
			// The limit was reached, but the window boundary gives 0. Avoid a
			// busy loop by returning a small delay.
			delay = minRetryDelay
		}
		return delay

	case entity.OperationMessage:
		usedMinute := snapshot.Current.MessageAttemptsLastMinute + r.ReservedMessagesMinute
		if limits.MessagesPerMinute > 0 && usedMinute+operation.Cost > limits.MessagesPerMinute {
			if snapshot.Current.MessageWindowRemaining > 0 {
				return snapshot.Current.MessageWindowRemaining
			}
			return minRetryDelay
		}
		return 0
	}
	return 0
}

func (r *RateLimiter) Release(operation entity.Operation) {
	r.mu.Lock()
	defer r.mu.Unlock()

	switch operation.Type {
	case entity.OperationRequest:
		r.ReservedRequestsSecond -= operation.Cost
		if r.ReservedRequestsSecond < 0 {
			r.ReservedRequestsSecond = 0
		}

		r.ReservedRequestsMinute -= operation.Cost
		if r.ReservedRequestsMinute < 0 {
			r.ReservedRequestsMinute = 0
		}
	case entity.OperationMessage:
		r.ReservedMessagesMinute -= operation.Cost
		if r.ReservedMessagesMinute < 0 {
			r.ReservedMessagesMinute = 0
		}
	}
}
