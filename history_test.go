package heartbeat

import (
	"reflect"
	"testing"
)

// appendBeats is a small helper that records beats with ascending sequence
// numbers for the given session into the store.
func appendBeats(h *HistoryStore, sessionID string, count int) {
	for i := 1; i <= count; i++ {
		h.Append(Beat{SessionID: sessionID, Sequence: int64(i), Transport: "websocket"})
	}
}

func sequences(beats []Beat) []int64 {
	out := make([]int64, len(beats))
	for i, b := range beats {
		out[i] = b.Sequence
	}
	return out
}

// TestRecentBeyondWindowAndCurrentCount reproduces the reported panic: a session
// holds 2 beats while the history window capacity is 8, and the client requests
// the most recent 10. The buggy clamp only narrowed the request when it was
// within the window capacity, so limit=10 (>8) was left untouched and the slice
// expression values[2-10:] underflowed, panicking with "slice bounds out of
// range [-8:]".
func TestRecentBeyondWindowAndCurrentCount(t *testing.T) {
	h := NewHistoryStore(8)
	appendBeats(h, "s1", 2)

	got := h.Recent("s1", 10)
	if len(got) != 2 {
		t.Fatalf("Recent(s1, 10) with 2 stored beats: got %d beats, want 2", len(got))
	}
	// The returned history must be the actually-available beats in order.
	if want := []int64{1, 2}; !reflect.DeepEqual(sequences(got), want) {
		t.Fatalf("Recent(s1, 10) ordering: got %v, want %v", sequences(got), want)
	}
}

// TestRecentBeyondWindowWhenFull requests more than the window capacity while
// the window is completely full, so the clamp must fall back to the window size.
func TestRecentBeyondWindowWhenFull(t *testing.T) {
	h := NewHistoryStore(8)
	appendBeats(h, "s1", 8)

	got := h.Recent("s1", 10)
	if len(got) != 8 {
		t.Fatalf("Recent(s1, 10) with full window: got %d beats, want 8", len(got))
	}
	if want := []int64{1, 2, 3, 4, 5, 6, 7, 8}; !reflect.DeepEqual(sequences(got), want) {
		t.Fatalf("Recent(s1, 10) ordering: got %v, want %v", sequences(got), want)
	}
}

// TestRecentWithinCurrentCount covers requests that do not exceed the number of
// stored beats: 1 and 2 both still work as before the fix.
func TestRecentWithinCurrentCount(t *testing.T) {
	h := NewHistoryStore(8)
	appendBeats(h, "s1", 2)

	if got := h.Recent("s1", 1); len(got) != 1 || got[0].Sequence != 2 {
		t.Fatalf("Recent(s1, 1): got %v, want [2]", sequences(got))
	}
	if got := h.Recent("s1", 2); len(got) != 2 {
		t.Fatalf("Recent(s1, 2): got %d beats, want 2", len(got))
	}
	if want := []int64{1, 2}; !reflect.DeepEqual(sequences(h.Recent("s1", 2)), want) {
		t.Fatalf("Recent(s1, 2) ordering: got %v, want %v", sequences(h.Recent("s1", 2)), want)
	}
}

// TestRecentZeroRequestReturnsEmpty asserts that a zero-count request returns an
// empty (non-nil-safe) result rather than panicking on values[len-0:].
func TestRecentZeroRequestReturnsEmpty(t *testing.T) {
	h := NewHistoryStore(8)
	appendBeats(h, "s1", 2)

	got := h.Recent("s1", 0)
	if len(got) != 0 {
		t.Fatalf("Recent(s1, 0): got %d beats, want 0", len(got))
	}
}

// TestRecentNegativeRequestReturnsEmpty treats a negative limit as zero.
func TestRecentNegativeRequestReturnsEmpty(t *testing.T) {
	h := NewHistoryStore(8)
	appendBeats(h, "s1", 2)

	got := h.Recent("s1", -5)
	if len(got) != 0 {
		t.Fatalf("Recent(s1, -5): got %d beats, want 0", len(got))
	}
}

// TestRecentOnUnknownSessionReturnsEmpty requests history for a session that
// has never recorded a beat; the window is empty, so the result must be empty
// regardless of how large the request is.
func TestRecentOnUnknownSessionReturnsEmpty(t *testing.T) {
	h := NewHistoryStore(8)

	if got := h.Recent("ghost", 10); len(got) != 0 {
		t.Fatalf("Recent(ghost, 10): got %d beats, want 0", len(got))
	}
	if got := h.Recent("ghost", 0); len(got) != 0 {
		t.Fatalf("Recent(ghost, 0): got %d beats, want 0", len(got))
	}
}

// TestRecentReturnsMostRecentOrdered verifies that when the request lands inside
// the available count the oldest excess is dropped and the remainder stays in
// chronological (ascending sequence) order.
func TestRecentReturnsMostRecentOrdered(t *testing.T) {
	h := NewHistoryStore(8)
	appendBeats(h, "s1", 5)

	got := h.Recent("s1", 3)
	if want := []int64{3, 4, 5}; !reflect.DeepEqual(sequences(got), want) {
		t.Fatalf("Recent(s1, 3): got %v, want %v", sequences(got), want)
	}
}

// TestRecentDoesNotShareBackingArray ensures the returned slice is an
// independent copy so callers cannot mutate the store's internal state.
func TestRecentDoesNotShareBackingArray(t *testing.T) {
	h := NewHistoryStore(8)
	appendBeats(h, "s1", 3)

	got := h.Recent("s1", 3)
	got[0].Sequence = 999

	fresh := h.Recent("s1", 3)
	if fresh[0].Sequence == 999 {
		t.Fatal("Recent returned a slice that shares backing array with the store")
	}
}
