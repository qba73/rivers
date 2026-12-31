package rivers_test

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/qba73/rivers"
)

func TestRunPeriodicallyStopsBetweenPolls(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	p := &rivers.Puller{Interval: time.Hour, Log: log.New(io.Discard, "", 0)}
	done := make(chan error, 1)
	go func() { done <- p.RunPeriodically(ctx) }()
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("RunPeriodically() got %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("puller kept waiting for the next tick after cancellation")
	}
}

func TestRunPeriodicallyStopsDuringRequest(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cancel()
		<-r.Context().Done()
	}))
	defer ts.Close()

	client := rivers.NewClient()
	client.BaseURL = ts.URL
	p := &rivers.Puller{Client: client, Interval: time.Millisecond, Log: log.New(io.Discard, "", 0)}
	done := make(chan error, 1)
	go func() { done <- p.RunPeriodically(ctx) }()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("RunPeriodically() got %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("puller kept retrying the canceled request")
	}
}
