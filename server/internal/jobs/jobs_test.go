package jobs

import (
	"context"
	"errors"
	"testing"

	"github.com/riverqueue/river"
)

type dispatchTestDispatcher struct {
	webhookIDs   []int64
	dispatchRuns int
	webhookErr   error
	actionErr    error
	actionDone   bool
}

func (d *dispatchTestDispatcher) WebhookIDs(context.Context, int64) ([]int64, error) {
	if d.webhookErr != nil {
		return nil, d.webhookErr
	}
	return append([]int64(nil), d.webhookIDs...), nil
}

func (d *dispatchTestDispatcher) DispatchActionsOnce(context.Context, int64) error {
	if d.actionDone {
		return nil
	}
	if d.actionErr != nil {
		return d.actionErr
	}
	d.dispatchRuns++
	d.actionDone = true
	return nil
}

func (*dispatchTestDispatcher) Deliver(context.Context, int64, int64) error { return nil }

func TestDispatchWorkerRunsActionsBeforeWebhookEnqueue(t *testing.T) {
	dispatcher := &dispatchTestDispatcher{webhookIDs: []int64{17}}
	insertErr := errors.New("injected webhook enqueue failure")
	worker := &dispatchWorker{
		d: dispatcher,
		insertDeliver: func(context.Context, DeliverArgs, *river.InsertOpts) error {
			return insertErr
		},
	}

	err := worker.Work(context.Background(), &river.Job[DispatchArgs]{Args: DispatchArgs{EventID: 23}})
	if !errors.Is(err, insertErr) {
		t.Fatalf("error=%v, want injected enqueue error", err)
	}
	if dispatcher.dispatchRuns != 1 {
		t.Fatalf("automatic actions ran %d times, want one run before retrying webhook enqueue", dispatcher.dispatchRuns)
	}
}

func TestDispatchArgsUseEventUniqueness(t *testing.T) {
	if !((DispatchArgs{}).InsertOpts().UniqueOpts.ByArgs) {
		t.Fatal("dispatch jobs must be unique by event arguments while retained")
	}
}

func TestDispatchWorkerStopsWhenWebhookLookupFails(t *testing.T) {
	lookupErr := errors.New("webhook lookup failed")
	dispatcher := &dispatchTestDispatcher{webhookErr: lookupErr}
	inserted := false
	worker := &dispatchWorker{
		d: dispatcher,
		insertDeliver: func(context.Context, DeliverArgs, *river.InsertOpts) error {
			inserted = true
			return nil
		},
	}

	err := worker.Work(context.Background(), &river.Job[DispatchArgs]{Args: DispatchArgs{EventID: 23}})
	if !errors.Is(err, lookupErr) {
		t.Fatalf("error=%v, want webhook lookup error", err)
	}
	if inserted || dispatcher.dispatchRuns != 0 {
		t.Fatalf("inserted=%t action runs=%d, want no insert and no action", inserted, dispatcher.dispatchRuns)
	}
}

func TestDispatchWorkerStopsBeforeWebhookEnqueueWhenActionsFail(t *testing.T) {
	actionErr := errors.New("automation lookup failed")
	dispatcher := &dispatchTestDispatcher{webhookIDs: []int64{17}, actionErr: actionErr}
	inserts := 0
	worker := &dispatchWorker{
		d: dispatcher,
		insertDeliver: func(context.Context, DeliverArgs, *river.InsertOpts) error {
			inserts++
			return nil
		},
	}

	err := worker.Work(context.Background(), &river.Job[DispatchArgs]{Args: DispatchArgs{EventID: 23}})
	if !errors.Is(err, actionErr) {
		t.Fatalf("error=%v, want action error", err)
	}
	if inserts != 0 || dispatcher.dispatchRuns != 0 {
		t.Fatalf("inserts=%d action runs=%d, want no inserts and no completed action", inserts, dispatcher.dispatchRuns)
	}
}

func TestDispatchWorkerRetryDoesNotDuplicateQueuedWebhooks(t *testing.T) {
	dispatcher := &dispatchTestDispatcher{webhookIDs: []int64{17, 18}}
	insertErr := errors.New("injected second webhook enqueue failure")
	failedOnce := false
	queued := make(map[DeliverArgs]bool)
	insertAttempts := make(map[DeliverArgs]int)
	inserted := 0
	uniqueOptsSeen := true
	worker := &dispatchWorker{
		d: dispatcher,
		insertDeliver: func(_ context.Context, args DeliverArgs, opts *river.InsertOpts) error {
			if !dispatcher.actionDone {
				t.Error("webhook enqueued before actions completed")
			}
			insertAttempts[args]++
			if !opts.UniqueOpts.ByArgs {
				uniqueOptsSeen = false
			}
			if args.WebhookID == 18 && !failedOnce {
				failedOnce = true
				return insertErr
			}
			if opts.UniqueOpts.ByArgs && queued[args] {
				return nil
			}
			queued[args] = true
			inserted++
			return nil
		},
	}
	job := &river.Job[DispatchArgs]{Args: DispatchArgs{EventID: 23}}

	if err := worker.Work(context.Background(), job); !errors.Is(err, insertErr) {
		t.Fatalf("first attempt error=%v, want injected enqueue error", err)
	}
	if dispatcher.dispatchRuns != 1 {
		t.Fatalf("automatic actions ran %d times before retry, want one durable completion", dispatcher.dispatchRuns)
	}
	if err := worker.Work(context.Background(), job); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if dispatcher.dispatchRuns != 1 {
		t.Fatalf("automatic actions ran %d times after retry, want one durable completion", dispatcher.dispatchRuns)
	}
	if inserted != 2 || insertAttempts[DeliverArgs{WebhookID: 17, EventID: 23}] != 2 || insertAttempts[DeliverArgs{WebhookID: 18, EventID: 23}] != 2 {
		t.Fatalf("inserted=%d attempts=%v, want two unique jobs and a retried insert for webhook 17", inserted, insertAttempts)
	}
	if !uniqueOptsSeen {
		t.Fatal("webhook insertion did not request River's persistent argument-based uniqueness")
	}
	for args, attempts := range insertAttempts {
		if args.EventID != 23 || attempts == 0 {
			t.Fatalf("unexpected insert attempts: %v", insertAttempts)
		}
	}
}

func TestDispatchWorkerDoesNotRunCompletedActionsAgain(t *testing.T) {
	dispatcher := &dispatchTestDispatcher{webhookIDs: []int64{17}, actionDone: true}
	worker := &dispatchWorker{d: dispatcher, insertDeliver: func(context.Context, DeliverArgs, *river.InsertOpts) error { return nil }}
	if err := worker.Work(context.Background(), &river.Job[DispatchArgs]{Args: DispatchArgs{EventID: 23}}); err != nil {
		t.Fatal(err)
	}
	if dispatcher.dispatchRuns != 0 {
		t.Fatalf("completed action ran %d times, want no repeated side effect", dispatcher.dispatchRuns)
	}
}

func TestDispatchWorkerRunsActionsBeforeEnqueuingWebhooks(t *testing.T) {
	dispatcher := &dispatchTestDispatcher{webhookIDs: []int64{17}}
	worker := &dispatchWorker{
		d: dispatcher,
		insertDeliver: func(context.Context, DeliverArgs, *river.InsertOpts) error {
			if dispatcher.dispatchRuns != 1 {
				t.Errorf("webhook was queued before the action ran")
			}
			return nil
		},
	}
	if err := worker.Work(context.Background(), &river.Job[DispatchArgs]{Args: DispatchArgs{EventID: 23}}); err != nil {
		t.Fatal(err)
	}
}
