package gui

import (
	"context"
	"testing"
	"time"

	"github.com/wrenlyte/mascut/internal/agent"
)

func TestADraftWaitsForTheAnswer(t *testing.T) {
	s := New()
	s.AnswerCreate("nobody asked") // must not block
	var kinds []string
	asked := make(chan bool, 1)
	ask := s.asker(func(e agent.Event) {
		kinds = append(kinds, e.Kind)
		if e.Kind == "ask" {
			asked <- true
		}
	})
	go func() {
		<-asked
		time.Sleep(20 * time.Millisecond)
		s.AnswerCreate("https://a.com/x")
	}()
	got, err := ask(context.Background(), "where?")
	if err != nil || got != "https://a.com/x" || len(kinds) != 2 || kinds[1] != "answered" {
		t.Fatalf("%q %v %v", got, err, kinds)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if got, err := ask(ctx, "where?"); got != "" || err == nil {
		t.Fatalf("%q %v", got, err)
	}
}
