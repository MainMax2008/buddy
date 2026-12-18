//go:build e2e

package main

import (
	"context"
	"testing"
)

func TestE2EFakeLevelReplies(t *testing.T) {
	histories := [][]DialogueMessage{
		nil,
		{{Role: "user", Text: "I like to practice English"}, {Role: "buddy", Text: "That sounds great!"}},
	}
	for _, history := range histories {
		ai := &e2eFakeAI{}
		simple, err := ai.Reply(context.Background(), history, "I like to practice English", levelSimple)
		if err != nil {
			t.Fatal(err)
		}
		complex, err := ai.Reply(context.Background(), history, "I like to practice English", levelComplex)
		if err != nil {
			t.Fatal(err)
		}
		wantSimple := "That sounds great!"
		if len(history) == 2 {
			wantSimple = "I remember your English practice."
		}
		if simple != wantSimple {
			t.Fatalf("simple(history=%d) = %q, want %q", len(history), simple, wantSimple)
		}
		if complex != complexFakeReply {
			t.Fatalf("complex(history=%d) = %q, want %q", len(history), complex, complexFakeReply)
		}
		if simple == complex {
			t.Fatalf("simple and complex replies are identical: %q", simple)
		}
	}
}
